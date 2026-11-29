import shlex
import unittest
from pathlib import Path


class StartEntryTests(unittest.TestCase):
    def test_double_click_chooses_anya_while_cli_forwards_arguments(self):
        root = Path(__file__).resolve().parent
        command = (root / "Start.cmd").read_text().splitlines()[1]
        self.assertEqual(shlex.split(command), ["%~dp0asd-launch.exe", "--pet", "--pet-style", "anya"])
        cli = (root / "asd.cmd").read_text()
        self.assertIn('"%~dp0asd-launch.exe" %*', cli)
        self.assertNotIn("--pet", cli)


if __name__ == "__main__":
    unittest.main()
