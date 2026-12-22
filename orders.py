from storage import transaction

with transaction(True) as db:
    db.execute(
        """CREATE TABLE IF NOT EXISTS payments(id TEXT PRIMARY KEY, cents INTEGER,device TEXT, state TEXT DEFAULT 'pendente',reason TEXT DEFAULT '',score INTEGER, sent_at INTEGER DEFAULT 0)"""
    )


def evaluate(cents, device):
    score = (55 if cents >= 100000 else 0) + (45 if device == "novo" else 0)
    if score == 100:
        return score, "recusado", "Valor alto em dispositivo novo"
    if score:
        return score, "revisão", "Valor alto" if score == 55 else "Dispositivo novo"
    return 0, "aprovado", "Dispositivo conhecido e valor abaixo do limite"


def settle(key):
    with transaction(True) as db:
        row = db.execute("SELECT * FROM payments WHERE id=?", (key,)).fetchone()
        if not row or row["state"] != "pendente":
            return False
        db.execute(
            "UPDATE payments SET score=?,state=?,reason=? WHERE id=?",
            (*evaluate(row["cents"], row["device"]), key),
        )
        return True


def pending(now):
    with transaction() as db:
        return [
            r[0]
            for r in db.execute(
                "SELECT id FROM payments WHERE state='pendente' AND sent_at<=? ORDER BY sent_at,rowid LIMIT 20",
                (now - 30,),
            )
        ]


def sent(key, now):
    with transaction(True) as db:
        db.execute("UPDATE payments SET sent_at=? WHERE id=?", (now, key))
