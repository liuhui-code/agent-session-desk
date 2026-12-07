import importlib.util
from pathlib import Path
import tempfile
import unittest


class FixedTeaPatchInputs(unittest.TestCase):
    def test_original_unified_context_is_accepted_but_bad_added_source_is_refused(self):
        tool = Path(__file__).resolve().parents[1] / 'experiments/tea-output-isolation/prepare.py'
        spec = importlib.util.spec_from_file_location('fixed_tea_inputs', tool)
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        with tempfile.TemporaryDirectory() as tmp:
            patch = Path(tmp) / 'source.patch'
            patch.write_text('--- a/go.go\n+++ b/go.go\n@@ -1 +1,2 @@\n \tcontext\n+\tvalid\n')
            module.validate_patch(patch)
            for added in ['+bad \n', '+ \tbad\n']:
                patch.write_text('--- a/go.go\n+++ b/go.go\n' + added)
                with self.assertRaises(ValueError):
                    module.validate_patch(patch)


if __name__ == '__main__':
    unittest.main()
