"""Exact-match candidates illustrate lifecycle rules, not semantic ranking."""
import sqlite3

QUERY = """
SELECT s.id, s.body, s.version
FROM candidate_index i
JOIN source_records s ON s.id = i.source_id
WHERE i.tenant = ? AND i.user_id = ? AND i.topic = ?
  AND s.tenant = i.tenant AND s.user_id = i.user_id
  AND s.version = i.source_version
  AND s.deleted = 0 AND s.allowed = 1
ORDER BY s.id
LIMIT 5;
"""


def fixture():
    db = sqlite3.connect(":memory:")
    db.executescript("""
    CREATE TABLE source_records (
        id TEXT PRIMARY KEY, tenant TEXT, user_id TEXT, topic TEXT,
        body TEXT, version INTEGER, deleted INTEGER, allowed INTEGER);
    CREATE TABLE candidate_index (
        source_id TEXT PRIMARY KEY, tenant TEXT, user_id TEXT,
        topic TEXT, source_version INTEGER);
    INSERT INTO source_records VALUES
      ('a','tenant-a','user-a','channel','email',1,0,1),
      ('b','tenant-b','user-a','channel','private-other-tenant',1,0,1),
      ('c','tenant-a','user-b','channel','private-other-user',1,0,1);
    """)
    rebuild(db)
    return db


def rebuild(db):
    with db:
        db.execute("DELETE FROM candidate_index")
        db.execute("""INSERT INTO candidate_index
            SELECT id,tenant,user_id,topic,version FROM source_records
            WHERE deleted=0 AND allowed=1""")


def candidates(db, tenant, user_id, topic):
    # The same trusted scope restricts discovery before current-state checks.
    return db.execute("""SELECT source_id FROM candidate_index
        WHERE tenant=? AND user_id=? AND topic=? ORDER BY source_id""",
        (tenant, user_id, topic)).fetchall()


def retrieve(db, tenant, user_id, topic):
    return db.execute(QUERY, (tenant, user_id, topic)).fetchall()


def correct(db):
    with db:
        db.execute("UPDATE source_records SET body='in_app',version=2 WHERE id='a'")


def revoke(db):
    with db:
        db.execute("UPDATE source_records SET allowed=0 WHERE id='a'")


def delete(db):
    with db:
        db.execute("UPDATE source_records SET deleted=1 WHERE id='a'")


if __name__ == "__main__":
    db = fixture()
    scope = ("tenant-a", "user-a", "channel")
    print("initial:", retrieve(db, *scope))
    correct(db)
    print("stale index:", retrieve(db, *scope))
    rebuild(db)
    print("reindexed:", retrieve(db, *scope))
    revoke(db)
    print("revoked:", retrieve(db, *scope))
    delete(db)
    rebuild(db)
    print("deleted then rebuilt:", retrieve(db, *scope))
    db.close()
