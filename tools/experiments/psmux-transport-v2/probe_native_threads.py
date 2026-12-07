#!/usr/bin/env python3
"""Measure only owned native backend threads before/during/after v2 clients.

macOS ps -M is explicit here; this is NOT Windows thread or kernel memory proof.
Inputs/outputs are controlled and public; auth stays in private pipes/temp files.
"""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile
import time


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def parse_thread_count(raw, pid):
    lines = [line for line in raw.splitlines() if line.strip()]
    if not lines or 'PID' not in lines[0].split():
        raise RuntimeError('thread table header missing')
    # Darwin leaves USER/TT blank on continuation rows. PID is right-aligned
    # under the same fixed column; splitting the whole row shifts its index.
    end = lines[0].index('PID') + len('PID')
    rows = lines[1:]
    values = [row[:end].split() for row in rows]
    if not values or any(not value or value[-1] != str(pid) for value in values):
        raise RuntimeError('owned thread observation incomplete or out of scope')
    return len(rows)


def threads(pid):
    # Darwin -M supplies its own table, even with -o. -c explicitly limits
    # COMMAND to the executable name; only the registered PID column is used.
    result = subprocess.run(['/bin/ps', '-M', '-c', '-p', str(pid)],
                            capture_output=True, timeout=2, check=True)
    return parse_thread_count(result.stdout.decode(), pid)


def parse_tcp_fds(raw, pid):
    fields = [line for line in raw.splitlines() if line]
    if not fields or fields[0] != 'p' + str(pid):
        raise RuntimeError('TCP descriptor scope missing')
    fds, types = set(), 0
    for field in fields[1:]:
        if field.startswith('f') and field[1:].isdigit() and field not in fds:
            fds.add(field)
        elif field in ('tIPv4', 'tIPv6'):
            types += 1
        else:
            raise RuntimeError('unexpected or duplicated TCP descriptor field')
    if not fds or types != len(fds):
        raise RuntimeError('TCP descriptor observation incomplete')
    return len(fds)


def tcp_fds(pid):
    result = subprocess.run(['/usr/sbin/lsof', '-nP', '-a', '-p', str(pid), '-iTCP', '-Fft'],
                            capture_output=True, timeout=2, check=True)
    return parse_tcp_fds(result.stdout.decode(), pid)


def sample(pids):
    # Preserve the range (including short-lived connection teardown); never
    # replace missing observations with zero or inspect unrelated processes.
    values, sockets = [], []
    for _ in range(3):
        values.append([threads(pid) for pid in pids])
        sockets.append([tcp_fds(pid) for pid in pids])
        time.sleep(0.05)
    return {'samples': values, 'minimum_total': min(map(sum, values)),
            'maximum_total': max(map(sum, values)), 'tcp_fd_samples': sockets,
            'tcp_fd_minimum': min(map(sum, sockets)), 'tcp_fd_maximum': max(map(sum, sockets))}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--backend', type=Path, required=True)
    parser.add_argument('--backend-sha256', required=True)
    parser.add_argument('--peer', type=Path, required=True)
    parser.add_argument('--evidence', type=Path, required=True)
    args = parser.parse_args()
    backend, peer = args.backend.resolve(), args.peer.resolve()
    if sha(backend) != args.backend_sha256 or args.evidence.exists():
        parser.error('exact frozen backend and fresh evidence required')
    args.evidence.mkdir()
    record = {'native_windows': False, 'method': 'macOS ps -M owned backend PID only',
              'backend_sha256': sha(backend), 'peer_sha256': sha(peer), 'phases': {},
              'raw_terminal_data': False, 'cleanup': []}
    with tempfile.TemporaryDirectory(prefix='asd-v2-native-threads-') as tmp:
        root = Path(tmp)
        config = root / 'config'
        config.write_text('')
        env = {'PATH': '/usr/bin:/bin', 'HOME': tmp, 'USERPROFILE': tmp,
               'TMPDIR': tmp, 'SHELL': '/bin/sh', 'TERM': 'xterm-256color',
               'LANG': 'C', 'PSMUX_NO_WARM': '1', 'PSMUX_ALLOW_NESTING': '1',
               'PSMUX_DATA_DIR': str(root / 'registry'), 'PSMUX_CONFIG_FILE': str(config),
               'XDG_CONFIG_HOME': str(root / 'config-home'), 'XDG_STATE_HOME': str(root / 'state')}
        namespace = 'asd_owned_thread_probe'
        sessions, pids, clients, endpoints = [], [], [], []

        def command(*argv):
            result = subprocess.run([str(backend), '-L', namespace, *argv],
                                    env=env, cwd=root, capture_output=True, timeout=8)
            if result.returncode:
                raise RuntimeError('owned native command failed; body omitted')
            return result.stdout

        try:
            for i in range(5):
                name = 'shell' + str(i)
                command('new-session', '-d', '-s', name, '-c', tmp, '-x', '120', '-y', '32', '--', '/bin/sh', '-i')
                sessions.append(name)
                base = str(root / 'registry') + '\\' + namespace + '__' + name
                pids.append(int(Path(base + '.pid').read_text().split(':')[0]))
                key, port = Path(base + '.key').read_text().strip(), int(Path(base + '.port').read_text())
                pane = int(command('list-panes', '-t', name, '-F', '#{pane_id}').decode().strip().lstrip('%'))
                endpoints.append({'Address': '127.0.0.1:' + str(port),
                                  'Options': {'Key': key, 'Session': name, 'Pane': pane, 'Width': 120, 'Height': 32}})
            record['phases']['before'] = sample(pids)
            for endpoint in endpoints:
                proc = subprocess.Popen([str(peer)], env=env, cwd=root,
                                        stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                        stderr=subprocess.DEVNULL, text=True)
                clients.append(proc)
                proc.stdin.write(json.dumps(endpoint) + '\n')
                proc.stdin.flush()
                ready = json.loads(proc.stdout.readline())
                if ready != {'features': 16383, 'ready': True}:
                    raise RuntimeError('fixed candidate not ready')
            record['phases']['five_views'] = sample(pids)
            for proc in clients:
                proc.stdin.write('{}\n')
                proc.stdin.flush()
                closed = json.loads(proc.stdout.readline())
                proc.stdin.close()
                if proc.wait(timeout=5) != 0 or closed != {'closed': True, 'go_quote': 0}:
                    raise RuntimeError('original peer owners did not exit')
            record['phases']['closed'] = sample(pids)
            before, during, closed = [record['phases'][key] for key in ('before', 'five_views', 'closed')]
            if during['minimum_total'] != before['minimum_total'] + 20:
                raise RuntimeError('five v2 clients did not match fixed three per-view workers plus one shared encoder per backend')
            if closed['maximum_total'] > before['maximum_total']:
                raise RuntimeError('native thread count did not return to baseline')
            if closed['tcp_fd_maximum'] > before['tcp_fd_maximum']:
                raise RuntimeError('native TCP descriptors did not return to baseline')
            record['passed'] = True
        finally:
            for proc in clients:
                if proc.poll() is None:
                    proc.stdin.close()
                    try:
                        proc.wait(timeout=5)
                    except subprocess.TimeoutExpired:
                        proc.terminate()  # ONLY this probe's helper, never the shell/backend
                        proc.wait(timeout=5)
                        record['helper_forced_cleanup'] = True
            for name in sessions:
                result = subprocess.run([str(backend), '-L', namespace, 'kill-session', '-t', name],
                                        env=env, cwd=root, capture_output=True, timeout=8)
                record['cleanup'].append({'owned_session': name, 'exit_code': result.returncode})
            (args.evidence / 'results.json').write_text(json.dumps(record, indent=2) + '\n')
    print(json.dumps({'passed': record.get('passed', False), 'phases': record['phases']}))


if __name__ == '__main__':
    main()
