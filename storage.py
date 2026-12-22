from contextlib import contextmanager
import sqlite3
import os
from pathlib import Path


@contextmanager
def transaction(write=False):
    path = Path(os.getenv("DATABASE", "data/app.db"))
    path.parent.mkdir(exist_ok=True, parents=True)
    db = sqlite3.connect(path, timeout=10)
    db.row_factory = sqlite3.Row
    db.execute("PRAGMA foreign_keys=ON")
    try:
        with db:
            db.execute("BEGIN IMMEDIATE" if write else "BEGIN")
            yield db
    finally:
        db.close()
