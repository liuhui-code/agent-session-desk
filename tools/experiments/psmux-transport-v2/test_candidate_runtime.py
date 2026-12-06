import hashlib
import json
from pathlib import Path
import tempfile
import unittest

from prepare_candidate_runtime import FEATURES, prepare


class CandidateRuntimeTests(unittest.TestCase):
    def source(self, root):
        source = root / 'prepared' / 'psmux-alpha.1'
        (source / 'src/server').mkdir(parents=True)
        (source / 'src/server/connection.rs').write_text(
            'AUTH_ALREADY_CHECKED;\nlet is_subscription = matches!(line.trim(), "x");\n')
        (source / 'src/transport_endpoint.rs').write_text(
            'Features(BASE | 16 | 64 | 128 | 256 | 512)\n')
        (source / 'Cargo.lock').write_text('fixed dependency set\n')
        files = {p.relative_to(source).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
                 for p in source.rglob('*') if p.is_file()}
        (source.parent / 'source-manifest.json').write_text(json.dumps({'source_files': files}))
        return source

    def test_only_authenticated_registration_and_feature_selection_change(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            source = self.source(root)
            prepared = prepare(source, root / 'candidate')
            record = json.loads((prepared.parent / 'source-manifest.json').read_text())
            self.assertEqual(record['changed_files'], ['src/server/connection.rs', 'src/transport_endpoint.rs'])
            self.assertEqual(record['features'], FEATURES)
            self.assertTrue(record['dependency_lock_unchanged'])
            self.assertFalse(record['fault_hooks'])
            self.assertFalse(record['clipboard_spy'])
            self.assertFalse(record['native_windows_executed'])
            text = (prepared / 'src/server/connection.rs').read_text()
            self.assertLess(text.index('AUTH_ALREADY_CHECKED'), text.index('transport_endpoint::serve'))
            self.assertNotIn('sleep(', text)
            self.assertNotIn('CLIPBOARD_SPY', text)
            with self.assertRaises(ValueError):
                prepare(source, root / 'candidate')

    def test_tampered_or_unlisted_sources_refuse_before_copy(self):
        for change in ('changed', 'extra', 'symlink'):
            with self.subTest(change=change), tempfile.TemporaryDirectory() as d:
                root = Path(d)
                source = self.source(root)
                if change == 'changed':
                    (source / 'Cargo.lock').write_text('wrong')
                elif change == 'extra':
                    (source / 'extra.rs').write_text('not tracked')
                else:
                    (source / 'link').symlink_to(source / 'Cargo.lock')
                with self.assertRaises(ValueError):
                    prepare(source, root / 'refused')
                self.assertFalse((root / 'refused').exists())


if __name__ == '__main__':
    unittest.main()
