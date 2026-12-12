import hashlib
import json
from pathlib import Path
import tempfile
import unittest

from prepare_metadata_fixture import prepare


class MetadataFixtureTests(unittest.TestCase):
    def source(self, directory):
        root = directory / 'source' / 'psmux-alpha.1'
        (root / 'src').mkdir(parents=True)
        (root / 'src/main.rs').write_text('mod types;\n')
        (root / 'src/pane.rs').write_text('''            if let Ok(mut parser) = term_reader.lock() {
                parser.process(&bytes);
            }
''')
        (root / 'src/server').mkdir()
        (root / 'src/server/mod.rs').write_text('                    let req = crate::input_request::normalize(req);\n')
        (root / 'Cargo.lock').write_text('fixed dependency lock\n')
        files = {p.relative_to(root).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
                 for p in root.rglob('*') if p.is_file()}
        (root.parent / 'source-manifest.json').write_text(json.dumps({'source_files': files}))
        return root

    def test_pause_stays_inside_original_lock_after_original_parser_without_protocol_changes(self):
        with tempfile.TemporaryDirectory() as directory:
            base = Path(directory)
            root = self.source(base)
            before = (root / 'src/pane.rs').read_text()
            output = prepare(root, base / 'fixture')
            pane = (output / 'src/pane.rs').read_text()
            self.assertIn('parser.process(&bytes);\n                crate::asd_metadata_fixture::pause(&bytes, pane_id);', pane)
            self.assertEqual((root / 'src/pane.rs').read_text(), before)
            role = (output / 'src/asd_metadata_fixture.rs').read_text()
            self.assertIn('bytes.contains(&0x1d)', role)
            self.assertIn('Duration::from_millis(900)', role)
            self.assertNotIn('TcpStream', role)
            self.assertIn('pub fn listing_entered()', role)
            self.assertIn('ASD_TEST_LISTING_READY', role)
            server = (output / 'src/server/mod.rs').read_text()
            self.assertIn('CtrlReq::ListPanes(_)', server)
            self.assertEqual(server.count('listing_entered()'), 1)
            self.assertNotIn('listing_entered()', (root / 'src/server/mod.rs').read_text())
            manifest = json.loads((output.parent / 'source-manifest.json').read_text())
            self.assertTrue(manifest['fixture_only'])
            self.assertFalse(manifest['native_windows_executed'])
            self.assertEqual(manifest['source_files']['Cargo.lock'], hashlib.sha256((root / 'Cargo.lock').read_bytes()).hexdigest())
            for name, digest in manifest['source_files'].items():
                self.assertEqual(hashlib.sha256((output / name).read_bytes()).hexdigest(), digest)

    def test_changed_unlisted_or_symlink_source_is_refused_before_destination_creation(self):
        for mode in ('changed', 'unlisted', 'symlink', 'root-link'):
            with self.subTest(mode=mode), tempfile.TemporaryDirectory() as directory:
                base = Path(directory)
                root = self.source(base)
                if mode == 'changed': (root / 'src/main.rs').write_text('different\n')
                elif mode == 'unlisted': (root / 'extra').write_text('extra')
                elif mode == 'symlink': (root / 'link').symlink_to(root / 'Cargo.lock')
                else:
                    alias = base / 'alias'
                    alias.symlink_to(root, target_is_directory=True)
                    root = alias
                with self.assertRaises(ValueError): prepare(root, base / 'fixture')
                self.assertFalse((base / 'fixture').exists())
