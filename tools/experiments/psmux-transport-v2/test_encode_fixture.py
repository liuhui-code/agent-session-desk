import hashlib
import json
from pathlib import Path
import tempfile
import unittest

from prepare_encode_fixture import prepare


class EncodeFixtureTests(unittest.TestCase):
    def source(self, root):
        source = root / 'prepared/psmux-alpha.1'
        (source / 'src').mkdir(parents=True)
        (source / 'src/transport_endpoint_rpc.rs').write_text(
            'fn original() {\n        let shared = if c.features.0 & 32 != 0 {\n'
            'REAL_ENCODER();\n};\n}\n')
        (source / 'Cargo.lock').write_text('fixed dependencies\n')
        record = {'source_files': {p.relative_to(source).as_posix():
                                   hashlib.sha256(p.read_bytes()).hexdigest()
                                   for p in source.rglob('*') if p.is_file()}}
        (source.parent / 'source-manifest.json').write_text(json.dumps(record))
        return source

    def test_original_encoder_and_lock_are_preserved_in_test_only_copy(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            source = self.source(root)
            prepared = prepare(source, root / 'fixture', 900)
            text = (prepared / 'src/transport_endpoint_rpc.rs').read_text()
            self.assertEqual(text.count('REAL_ENCODER();'), 1)
            self.assertLess(text.index('if r.seq == 2'), text.index('REAL_ENCODER();'))
            self.assertEqual((prepared / 'Cargo.lock').read_bytes(),
                             (source / 'Cargo.lock').read_bytes())
            self.assertNotIn('ASD_TEST_ENCODE_ENTERED',
                             (source / 'src/transport_endpoint_rpc.rs').read_text())
            record = json.loads((prepared.parent / 'source-manifest.json').read_text())
            self.assertTrue(record['test_only'])
            self.assertTrue(record['real_encoder_preserved'])
            self.assertFalse(record['native_windows_executed'])

    def test_invalid_or_ambiguous_inputs_refuse_before_copy(self):
        for fault in ('tamper', 'extra', 'ambiguous', 'zero', 'too_long', 'symlink'):
            with self.subTest(fault=fault), tempfile.TemporaryDirectory() as d:
                root = Path(d)
                source = self.source(root)
                if fault == 'tamper':
                    (source / 'Cargo.lock').write_text('changed')
                if fault == 'extra':
                    (source / 'extra.rs').write_text('unlisted')
                if fault == 'ambiguous':
                    p = source / 'src/transport_other.rs'
                    p.write_bytes((source / 'src/transport_endpoint_rpc.rs').read_bytes())
                    record = json.loads((source.parent / 'source-manifest.json').read_text())
                    record['source_files']['src/transport_other.rs'] = hashlib.sha256(p.read_bytes()).hexdigest()
                    (source.parent / 'source-manifest.json').write_text(json.dumps(record))
                if fault == 'symlink':
                    (source / 'link').symlink_to(source / 'Cargo.lock')
                with self.assertRaises(ValueError):
                    prepare(source, root / 'refused', {'zero': 0, 'too_long': 4001}.get(fault, 900))
                self.assertFalse((root / 'refused').exists())


if __name__ == '__main__':
    unittest.main()
