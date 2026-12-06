import tempfile
from pathlib import Path
import unittest

from prepare_upstream_tests import prepare_module_paths


class UpstreamModulePathTests(unittest.TestCase):
    def test_inline_windows_module_can_resolve_existing_relative_test(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            (root / 'src').mkdir()
            (root / 'tests-rs').mkdir()
            target = root / 'tests-rs/test_issue447_kill_pid_reuse.rs'
            target.write_text('// original test input\n')
            before = target.read_bytes()
            prepare_module_paths(root)
            path = root / 'src/platform/process_kill/../../../tests-rs/test_issue447_kill_pid_reuse.rs'
            self.assertTrue(path.is_file())
            self.assertEqual(path.read_bytes(), before)
            self.assertEqual(sorted(p.relative_to(root).as_posix()
                                    for p in root.rglob('*') if p.is_file()),
                             ['tests-rs/test_issue447_kill_pid_reuse.rs'])
            prepare_module_paths(root)  # Idempotent; adds no source or test code.


if __name__ == '__main__':
    unittest.main()
