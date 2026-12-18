import unittest
from example import QUERY, fixture


class SequenceTests(unittest.TestCase):
    def test_run_boundaries_versions_and_denominator(self):
        db = fixture()
        self.addCleanup(db.close)
        actual = {row[:3]: row[3:] for row in db.execute(QUERY)}
        self.assertEqual(actual, {
            ("resolve_customer", "v1", "failed"): (1, 1),
            ("resolve_customer", "v1", "completed"): (3, 0),
            ("resolve_customer", "v2", "completed"): (1, 0),
        })
        # Physical insertion order must not replace the per-run sequence.
        db.execute("INSERT INTO runs VALUES ('g','other_task','v1','failed')")
        db.executemany("INSERT INTO events VALUES (?,?,?)", [
            ("g", 3, "search_customer"), ("g", 1, "search_customer"),
            ("g", 2, "clarify_customer"),
        ])
        actual = {row[:3]: row[3:] for row in db.execute(QUERY)}
        self.assertEqual(actual[("other_task", "v1", "failed")], (1, 0))


if __name__ == "__main__":
    unittest.main()
