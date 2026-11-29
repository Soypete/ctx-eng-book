"""Synthetic executed-tool events; counts are fixtures, not empirical results."""
import sqlite3

QUERY = """
WITH ordered AS (
  SELECT run_id, tool,
         LAG(tool) OVER (PARTITION BY run_id ORDER BY seq) AS previous
  FROM events
), per_run AS (
  SELECT run_id, MAX(tool = 'search_customer'
    AND previous = 'search_customer') AS repeated
  FROM ordered GROUP BY run_id
)
SELECT r.task, r.contract_version, r.outcome,
       COUNT(*) AS runs, SUM(COALESCE(p.repeated, 0)) AS repeated_runs
FROM runs r LEFT JOIN per_run p ON p.run_id = r.id
WHERE r.outcome IN ('completed', 'failed')
GROUP BY r.task, r.contract_version, r.outcome;
"""


def fixture():
    db = sqlite3.connect(":memory:")
    db.execute("PRAGMA foreign_keys = ON")
    db.executescript("""
    CREATE TABLE runs(id TEXT PRIMARY KEY, task TEXT, contract_version TEXT,
                      outcome TEXT);
    CREATE TABLE events(run_id TEXT REFERENCES runs(id), seq INTEGER,
                        tool TEXT, PRIMARY KEY(run_id, seq));
    """)
    db.executemany("INSERT INTO runs VALUES (?,?,?,?)", [
        ("a", "resolve_customer", "v1", "failed"),
        ("b", "resolve_customer", "v1", "completed"),
        ("c", "resolve_customer", "v1", "completed"),
        ("d", "resolve_customer", "v2", "completed"),
        ("e", "resolve_customer", "v2", "running"),
        ("f", "resolve_customer", "v1", "completed"),
    ])
    db.executemany("INSERT INTO events VALUES (?,?,?)", [
        ("a", 1, "search_customer"), ("a", 2, "search_customer"),
        ("b", 1, "search_customer"), ("c", 1, "search_customer"),
        ("d", 1, "search_customer"), ("d", 2, "clarify_customer"),
        ("e", 1, "search_customer"), ("e", 2, "search_customer"),
    ])
    return db


if __name__ == "__main__":
    db = fixture()
    for row in db.execute(QUERY):
        print(row)
    print("excluded incomplete runs:", db.execute(
        "SELECT COUNT(*) FROM runs WHERE outcome NOT IN ('completed','failed')"
    ).fetchone()[0])
    db.close()
