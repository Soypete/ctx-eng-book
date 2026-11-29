from pathlib import Path
import tempfile
import unittest
from example import Scope, connect, forget, read, write


class PreferenceTests(unittest.TestCase):
    def test_lifecycle_and_scope(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "state.sqlite"
            scope = Scope("tenant-a", "user-a")
            db = connect(path)
            write(db, scope, "email", "event-1", 0)
            db.close()
            db = connect(path)
            self.addCleanup(db.close)
            self.assertEqual(read(db, scope)["channel"], "email")
            self.assertIsNone(read(db, Scope("tenant-b", "user-a")))
            self.assertIsNone(read(db, Scope("tenant-a", "user-b")))
            write(db, scope, "in_app", "event-2", 1)
            with self.assertRaisesRegex(ValueError, "version conflict"):
                write(db, scope, "email", "late-event", 1)
            self.assertEqual(read(db, scope), {
                "channel": "in_app", "source_event": "event-2", "version": 2})
            forget(db, Scope("tenant-b", "user-a"))
            self.assertIsNotNone(read(db, scope))
            forget(db, scope)
            self.assertIsNone(read(db, scope))


if __name__ == "__main__":
    unittest.main()
