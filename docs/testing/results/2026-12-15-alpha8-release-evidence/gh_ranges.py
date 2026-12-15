"""Read-only, digest-checked gh API byte ranges; no token/redirect handling."""
from concurrent.futures import ThreadPoolExecutor
import hashlib
from pathlib import Path
import subprocess


def download(endpoint, size, expected, target, accept=None):
    count = 16 if size > 16 * 1024 * 1024 else (8 if size > 4 * 1024 * 1024 else 1)
    width = (size + count - 1) // count
    ranges = [(i, start, min(size, start + width) - 1)
              for i, start in enumerate(range(0, size, width))]
    def part(spec):
        i, start, end = spec
        command = ['gh', 'api', endpoint, '--method', 'GET', '--include', '-H',
                   'Range: bytes=' + str(start) + '-' + str(end)]
        if accept:
            command += ['-H', 'Accept: ' + accept]
        for attempt in range(3):
            response = subprocess.run(command, stdout=subprocess.PIPE,
                                      stderr=subprocess.PIPE, timeout=300)
            if response.returncode:
                if attempt < 2:
                    continue
                raise RuntimeError('gh range read failed for segment ' + str(i))
            header, sep, body = response.stdout.partition(b'\r\n\r\n')
            if not sep:
                header, sep, body = response.stdout.partition(b'\n\n')
            lines = header.decode('latin1').splitlines()
            headers = dict((k.strip().lower(), v.strip()) for line in lines[1:] if ':' in line
                           for k, v in [line.split(':', 1)])
            if '206' in lines[0]:
                assert headers.get('content-range') == 'bytes ' + str(start) + '-' + str(end) + '/' + str(size)
            else:
                assert count == 1 and '200' in lines[0], 'Range unsupported'
            if len(body) == end - start + 1:
                break
            assert attempt < 2, 'Partial segment after bounded retries'
        return body, {'index': i, 'start': start, 'end': end, 'size': len(body),
                      'sha256': hashlib.sha256(body).hexdigest()}
    with ThreadPoolExecutor(max_workers=count) as pool:
        parts = list(pool.map(part, ranges))
    h = hashlib.sha256()
    with Path(target).open('xb') as f:
        for body, receipt in parts:
            h.update(body)
            f.write(body)
    actual = h.hexdigest()
    assert Path(target).stat().st_size == size and actual == expected, 'Digest mismatch'
    return {'size': size, 'sha256': actual, 'segments': [receipt for _, receipt in parts]}
