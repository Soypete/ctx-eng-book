import unittest
from example import candidates, correct, delete, fixture, rebuild, retrieve, revoke


class StateTrajectoryTests(unittest.TestCase):
    def test_correction_revocation_deletion_and_rebuild(self):
        db = fixture()
        self.addCleanup(db.close)
        scope = ("tenant-a", "user-a", "channel")
        self.assertEqual(candidates(db, *scope), [("a",)])
        self.assertEqual(retrieve(db, *scope), [("a", "email", 1)])
        correct(db)
        self.assertEqual(candidates(db, *scope), [("a",)])
        self.assertEqual(retrieve(db, *scope), [])
        rebuild(db)
        self.assertEqual(retrieve(db, *scope), [("a", "in_app", 2)])
        revoke(db)
        self.assertEqual(candidates(db, *scope), [("a",)])
        self.assertEqual(retrieve(db, *scope), [])
        # Exercise deletion independently of denial.
        db.execute("UPDATE source_records SET allowed=1 WHERE id='a'")
        delete(db)
        self.assertEqual(retrieve(db, *scope), [])
        rebuild(db)
        self.assertEqual(candidates(db, *scope), [])
        self.assertEqual(retrieve(db, *scope), [])
        self.assertEqual(retrieve(db, "tenant-a", "user-b", "channel"),
                         [("c", "private-other-user", 1)])


if __name__ == "__main__":
    unittest.main()
