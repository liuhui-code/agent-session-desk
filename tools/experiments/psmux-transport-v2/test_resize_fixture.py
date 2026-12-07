import hashlib
import json
from pathlib import Path
import tempfile
import unittest

from prepare_resize_fault import prepare


class ResizeFixtureTests(unittest.TestCase):
    def source(self, root, asynchronous):
        source = root / 'base/psmux-alpha.1'
        (source / 'src').mkdir(parents=True)
        (source / 'src/main.rs').write_text('mod types;\n')
        (source / 'Cargo.lock').write_text('fixed dependency set\n')
        name, body = ('native_resize_job.rs',
                      'let handle = p.master.try_clone_resizer().map_err(|_| bad("native-unsupported"))?;') if asynchronous else (
                          'tree.rs', 'let _ = crate::resize_observation::record(pane.master.resize(')
        (source / 'src' / name).write_text(body + '\n')
        self.manifest(source)
        return source

    def manifest(self, source):
        record = {'source_files': {
            p.relative_to(source).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
            for p in source.rglob('*') if p.is_file()}}
        (source.parent / 'source-manifest.json').write_text(json.dumps(record))

    def test_original_native_call_and_dependency_are_retained_for_both_roles(self):
        for asynchronous in [False, True]:
            with self.subTest(asynchronous=asynchronous), tempfile.TemporaryDirectory() as d:
                root = Path(d)
                source = self.source(root, asynchronous)
                prepared = prepare(source, root / 'fixture')
                data = json.loads((prepared.parent / 'source-manifest.json').read_text())
                self.assertTrue(data['fixture_only'])
                self.assertTrue(data['original_resize_called'])
                self.assertFalse(data['input_replaced'])
                self.assertEqual(data['asynchronous_boundary'], asynchronous)
                self.assertEqual((prepared / 'Cargo.lock').read_bytes(), (source / 'Cargo.lock').read_bytes())
                helper = (prepared / 'src/asd_resize_fixture.rs').read_text()
                self.assertIn('from_millis(900)', helper)
                self.assertNotIn('ASD_TEST_RESIZE_ARM', (source / 'src/main.rs').read_text())
                if asynchronous:
                    self.assertIn('self.inner.resize(size)', helper)
                else:
                    self.assertIn('pane.master.resize(', (prepared / 'src/tree.rs').read_text())

    def test_changed_extra_or_linked_source_is_refused_before_copy(self):
        for fault in ['changed', 'extra', 'linked']:
            with self.subTest(fault=fault), tempfile.TemporaryDirectory() as d:
                root = Path(d)
                source = self.source(root, True)
                if fault == 'changed':
                    (source / 'Cargo.lock').write_text('changed')
                elif fault == 'extra':
                    (source / 'extra').write_text('unlisted')
                else:
                    (source / 'alias').symlink_to(source / 'Cargo.lock')
                    self.manifest(source)  # Even a declared link must not be followed.
                with self.assertRaises(ValueError):
                    prepare(source, root / 'refused')
                self.assertFalse((root / 'refused').exists())


if __name__ == '__main__':
    unittest.main()
