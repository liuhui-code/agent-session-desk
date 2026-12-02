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

class PortableDatabaseHandleTests(unittest.TestCase):
    def test_readonly_checks_close_connections_before_fixture_cleanup(self):
        import sqlite3
        from unittest.mock import patch
        from verify_portable import schema, table_rows
        connections = []
        real_connect = sqlite3.connect

        class ObservedConnection(sqlite3.Connection):
            explicitly_closed = False

            def close(self):
                self.explicitly_closed = True
                return super().close()

        def connect(*args, **kwargs):
            c = real_connect(*args, factory=ObservedConnection, **kwargs)
            connections.append(c)
            return c

        with tempfile.TemporaryDirectory() as d:
            database = Path(d) / 'fixture.sqlite3'
            c = real_connect(database)
            c.execute('CREATE TABLE fixture(value TEXT)')
            c.execute("INSERT INTO fixture VALUES ('retained')")
            c.commit()
            c.close()
            try:
                with patch('verify_portable.sqlite3.connect', connect):
                    self.assertEqual(schema(database), 0)
                    self.assertEqual(table_rows(database), {'fixture': [('retained',)]})
                self.assertTrue(all(c.explicitly_closed for c in connections), 'read-only handles must not depend on GC before Windows cleanup')
            finally:
                for c in connections:
                    c.close()
