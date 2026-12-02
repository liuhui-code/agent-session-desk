import hashlib
import json
import tempfile
import unittest
from pathlib import Path

from verify_portable import verify_manifest


class PortableManifestTests(unittest.TestCase):
    def test_changed_payload_is_rejected_before_execution(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            (root / "asd.exe").write_bytes(b"original fixture")
            (root / "manifest.json").write_text(json.dumps({"files": {
                "asd.exe": hashlib.sha256(b"original fixture").hexdigest()}}))
            (root / "asd.exe").write_bytes(b"changed fixture")
            with self.assertRaises(ValueError):
                verify_manifest(root)
