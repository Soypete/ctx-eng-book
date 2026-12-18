"""Versioned preference storage with trusted, application-supplied scope."""
from dataclasses import dataclass
from pathlib import Path
import sqlite3
import tempfile


@dataclass(frozen=True)
class Scope:
    tenant: str
    user_id: str


def connect(path):
    db = sqlite3.connect(path)
    db.row_factory = sqlite3.Row
    db.execute("""CREATE TABLE IF NOT EXISTS preferences (
        tenant TEXT, user_id TEXT, channel TEXT NOT NULL,
        source_event TEXT NOT NULL, version INTEGER NOT NULL,
        PRIMARY KEY(tenant, user_id))""")
    return db


def write(db, scope, channel, source_event, expected_version):
    if not scope.tenant or not scope.user_id or not source_event:
        raise ValueError("scope and source required")
    if channel not in ("email", "in_app"):
        raise ValueError("unsupported channel")
    with db:
        if expected_version == 0:
            try:
                db.execute("INSERT INTO preferences VALUES (?,?,?,?,1)",
                           (scope.tenant, scope.user_id, channel, source_event))
            except sqlite3.IntegrityError as exc:
                raise ValueError("version conflict") from exc
        else:
            changed = db.execute("""UPDATE preferences
                SET channel=?, source_event=?, version=version+1
                WHERE tenant=? AND user_id=? AND version=?""",
                (channel, source_event, scope.tenant, scope.user_id,
                 expected_version)).rowcount
            if changed != 1:
                raise ValueError("version conflict")


def read(db, scope):
    # Scope is supplied by the authenticated application, not generated text.
    row = db.execute(
        """SELECT channel, source_event, version FROM preferences
           WHERE tenant = ? AND user_id = ?""",
        (scope.tenant, scope.user_id),
    ).fetchone()
    return None if row is None else dict(row)


def forget(db, scope):
    with db:
        db.execute("DELETE FROM preferences WHERE tenant=? AND user_id=?",
                   (scope.tenant, scope.user_id))


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as directory:
        path = Path(directory) / "preferences.sqlite"
        scope = Scope("tenant-a", "user-a")
        db = connect(path)
        write(db, scope, "email", "event-1", 0)
        db.close()
        db = connect(path)
        print("after reopen:", read(db, scope))
        write(db, scope, "in_app", "event-2", 1)
        print("after correction:", read(db, scope))
        forget(db, scope)
        print("after deletion:", read(db, scope))
        db.close()
