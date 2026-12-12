#!/usr/bin/env python3
"""Restore original MIT test inputs from fixed psmux commit 20aa1d7.

No upstream production, dependency or build file is overlaid. The released ASD
archive is pinned independently; existing source/owned tests may not be replaced.
"""
import argparse
import hashlib
import json
from pathlib import Path, PurePosixPath
import shutil
import subprocess
import tarfile
import zipfile

COMMIT = '20aa1d7254ee93f64dafa059ef89341d9767470a'
UPSTREAM = '1eec5930cf878ee543488400c4038becded815cee3f7c63b47528b34b9805844'
BASE = '536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767'
DIFFERENCES = {'crates/vt100-psmux/src/grid.rs': 'different', 'src/main.rs': 'different',
               'src/mouse_routing.rs': 'missing', 'src/window_ops.rs': 'different'}
REQUIRED = ('tests-rs/test_pr267_backpressure_proof.rs',
            'tests-rs/test_issue673_scrollback_cow.rs', 'tests-rs/test_cmdbuilder.rs')


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def inputs(root):
    return {p.relative_to(root).as_posix(): sha(p) for p in sorted(root.rglob('*')) if p.is_file()}


def allowed(path):
    parts = path.parts
    return (parts[0] in ('tests-rs', 'tests', 'snapshots', 'test-fixtures')
            or len(parts) > 2 and parts[0] == 'crates' and parts[2] in ('tests', 'snapshots'))


def prepare_module_paths(root):
    # rustc resolves #[path] inside inline Windows modules through this directory
    # before walking `..`. Archives omit empty directories; no source is added.
    for module in ('process_kill', 'process_info'):
        (root / 'src/platform' / module).mkdir(parents=True, exist_ok=True)


def prepare(source, base, archive, destination, adapt_for_asd=False):
    source, destination = source.resolve(), destination.resolve()
    if sha(base) != BASE or sha(archive) != UPSTREAM or destination.exists():
        raise ValueError('exact immutable inputs and fresh destination required')
    before = inputs(source)
    manifest = json.loads((source.parent / 'source-manifest.json').read_text())
    if before != manifest['source_files'] or any(p.is_symlink() for p in source.rglob('*')):
        raise ValueError('prepared source differs')
    with zipfile.ZipFile(base) as z:
        original = {str(PurePosixPath(i.filename).relative_to('psmux-alpha.1')):
                    hashlib.sha256(z.read(i)).hexdigest() for i in z.infolist() if not i.is_dir()}
    with tarfile.open(archive) as t:
        members = t.getmembers()
        if len(members) > 30000:
            raise ValueError('upstream archive too large')
        production, tests = {}, {}
        for item in members:
            if not item.isfile():
                continue
            path = PurePosixPath(item.name)
            if (not path.parts or path.parts[0] != 'psmux-' + COMMIT or path.is_absolute()
                    or '..' in path.parts or '\\' in item.name or item.size > 16 << 20):
                raise ValueError('unsafe upstream archive member')
            relative = PurePosixPath(*path.parts[1:])
            if str(relative) in original:
                production[str(relative)] = hashlib.sha256(t.extractfile(item).read()).hexdigest()
            if allowed(relative):
                tests[str(relative)] = item
        differences = {p: ('missing' if p not in production else 'different')
                       for p, h in original.items() if production.get(p) != h}
        if differences != DIFFERENCES:
            raise ValueError('upstream production relation changed')
        if not all(p in tests for p in REQUIRED) or sum(i.size for i in tests.values()) > 64 << 20:
            raise ValueError('required test inputs missing or over budget')
        identical = []
        for name in sorted(set(tests) & set(before)):
            if hashlib.sha256(t.extractfile(tests[name]).read()).hexdigest() != before[name]:
                raise ValueError('upstream tests would overwrite a different existing test')
            identical.append(name)
        for name in identical:
            del tests[name]
        root = destination / source.name
        shutil.copytree(source, root)
        prepare_module_paths(root)
        restored = {}
        for name, item in sorted(tests.items()):
            path = root / name
            path.parent.mkdir(parents=True, exist_ok=True)
            content = t.extractfile(item).read()
            path.write_bytes(content)
            restored[name] = hashlib.sha256(content).hexdigest()
    after = inputs(root)
    if any(after.get(name) != digest for name, digest in before.items()):
        raise ValueError('restoration changed existing source')
    adaptation = None
    if adapt_for_asd:
        patch = Path(__file__).with_name('upstream-test-adaptation.patch')
        if not (root / 'src/transport_endpoint_rpc.rs').is_file():
            raise ValueError('ASD API adaptation requires the prepared transport source')
        for extra in (['--check'], []):
            subprocess.run(['git', 'apply', *extra, str(patch.resolve())], cwd=root,
                           capture_output=True, check=True)
        control_patch = None
        if (root / 'src/control_queue.rs').is_file():
            control_patch = Path(__file__).with_name('upstream-control-test-adaptation.patch')
            for extra in (['--check'], []):
                subprocess.run(['git', 'apply', *extra, str(control_patch.resolve())], cwd=root,
                               capture_output=True, check=True)
        checked_patch = None
        if (root / 'src/format_expansion.rs').is_file():
            checked_patch = Path(__file__).with_name('upstream-checked-expansion-test-adaptation.patch')
            for extra in (['--check'], []):
                subprocess.run(['git', 'apply', *extra, str(checked_patch.resolve())], cwd=root,
                               capture_output=True, check=True)
        native_patch = None
        if (root / 'src/format_native.rs').is_file():
            native_patch = Path(__file__).with_name('upstream-native-format-test-adaptation.patch')
            for extra in (['--check'], []):
                subprocess.run(['git', 'apply', *extra, str(native_patch.resolve())], cwd=root,
                               capture_output=True, check=True)
        background_patch = None
        if (root / 'src/format_background.rs').is_file():
            background_patch = Path(__file__).with_name('upstream-background-test-adaptation.patch')
            for extra in (['--check'], []):
                subprocess.run(['git', 'apply', *extra, str(background_patch.resolve())], cwd=root,
                               capture_output=True, check=True)
        run_shell_patch = None
        if (root / 'src/run_shell_jobs.rs').is_file():
            run_shell_patch = Path(__file__).with_name('upstream-run-shell-test-adaptation.patch')
            for extra in (['--check'], []):
                subprocess.run(['git', 'apply', *extra, str(run_shell_patch.resolve())], cwd=root,
                               capture_output=True, check=True)
        adapted = inputs(root)
        changed = sorted(p for p in after if adapted.get(p) != after[p])
        expected = sorted(['src/util.rs', 'tests-rs/test_select_pane_input_off.rs',
                           'tests-rs/test_issue361_fastdump_hyperlink.rs',
                           'tests-rs/test_pr267_backpressure_proof.rs',
                           'tests-rs/test_issue759_session_name_frame.rs',
                           'tests-rs/test_respawn_pane_refusal_survives.rs'])
        if control_patch:
            expected = sorted(expected + ['tests-rs/test_resize_window_compat.rs'])
        if checked_patch:
            expected = sorted(expected + ['tests-rs/test_set_option_control.rs'])
        if native_patch:
            expected = sorted(expected + ['tests-rs/test_issue615_warm_claim_cwd_hint.rs'])
        if background_patch:
            expected = sorted(expected + ['tests-rs/test_issue272_format_shell_cache.rs',
                                          'tests-rs/test_render_path_async_format.rs'])
        if run_shell_patch:
            expected = sorted(expected + ['tests-rs/test_commands_new.rs',
                                          'tests-rs/test_flag_parity.rs',
                                          'tests-rs/test_run_shell_resolve.rs'])
        if changed != expected or set(adapted) != set(after):
            raise ValueError('test adaptation changed an unexpected file')
        adaptation = {'sha256': sha(patch), 'changed_files': changed,
                      'control_fixture_patch_sha256': sha(control_patch) if control_patch else None,
                      'checked_fixture_patch_sha256': sha(checked_patch) if checked_patch else None,
                      'native_fixture_patch_sha256': sha(native_patch) if native_patch else None,
                      'background_fixture_patch_sha256': sha(background_patch) if background_patch else None,
                      'run_shell_fixture_patch_sha256': sha(run_shell_patch) if run_shell_patch else None,
                      'util_scope': 'cfg(test) existing StubMasterPty/StubChild only',
                      'before': {name: after[name] for name in changed},
                      'after': {name: adapted[name] for name in changed}}
        after = adapted
        if (root / 'src/connection_readers.rs').is_file():
            # Original connection-loop contract test is registered only in
            # this restored test tree. The production source/bundle is unchanged.
            owned = Path(__file__).with_name('control_connection_native_tests.rs')
            if owned.is_symlink() or len(owned.read_text().splitlines()) > 500:
                raise ValueError('invalid owned connection test')
            registration = root / 'src/main.rs'
            prior = sha(registration)
            text = registration.read_text()
            if 'mod control_connection_native_tests;' in text:
                raise ValueError('connection test is already registered')
            registration.write_text(text + '\n#[cfg(test)]\nmod control_connection_native_tests;\n')
            shutil.copyfile(owned, root / 'src' / owned.name)
            adaptation['additional_asd_tests'] = {
                'file': 'src/' + owned.name, 'sha256': sha(owned),
                'registration': 'src/main.rs', 'before': prior,
                'after': sha(registration), 'scope': 'cfg(test) only; real TCP and original connection loop'}
            after = inputs(root)
    record = {'upstream_commit': COMMIT, 'upstream_archive_sha256': UPSTREAM,
              'base_archive_sha256': BASE, 'base_upstream_differences': differences,
              'existing_files_unchanged': len(before), 'identical_existing_tests': identical, 'restored_tests': restored,
              'dependency_lock_unchanged': after['Cargo.lock'] == before['Cargo.lock'],
              'source_files': after, 'test_only_adaptation': adaptation, 'native_windows_executed': False}
    (destination / 'source-manifest.json').write_text(json.dumps(record, indent=2) + '\n')
    return root


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for key in ('source', 'base', 'archive', 'destination'):
        parser.add_argument('--' + key, type=Path, required=True)
    parser.add_argument('--adapt-for-asd', action='store_true')
    args = parser.parse_args()
    print(prepare(args.source, args.base, args.archive, args.destination, args.adapt_for_asd))


if __name__ == '__main__':
    main()
