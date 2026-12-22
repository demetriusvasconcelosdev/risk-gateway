from uuid import UUID
from typing import Literal
from fastapi import HTTPException
from pydantic import BaseModel, Field
from web import app
from orders import transaction


class Request(BaseModel):
    id: UUID
    cents: int = Field(strict=True, gt=0, le=10000000)
    device: Literal["novo", "conhecido"]


@app.post("/payments", summary="Enfileirar autorização simulada", status_code=202)
def submit(order: Request):
    key = str(order.id)
    with transaction(True) as db:
        db.execute(
            "INSERT OR IGNORE INTO payments(id,cents,device) VALUES(?,?,?)",
            (key, order.cents, order.device),
        )
        row = db.execute("SELECT * FROM payments WHERE id=?", (key,)).fetchone()
        if row["cents"] != order.cents or row["device"] != order.device:
            raise HTTPException(409, "Chave pertence a outro pedido")
        return dict(row)


@app.get("/payments", summary="Listar últimas 20 análises")
def recent():
    with transaction() as db:
        return [
            dict(x)
            for x in db.execute("SELECT * FROM payments ORDER BY rowid DESC LIMIT 20")
        ]


@app.get("/payments/{key}", summary="Consultar decisão pelo identificador")
def status(key: UUID):
    with transaction() as db:
        row = db.execute("SELECT * FROM payments WHERE id=?", (str(key),)).fetchone()
        if not row:
            raise HTTPException(404, "Pedido inexistente")
        return dict(row)


class Review(BaseModel):
    decision: Literal["aprovado", "recusado"]


@app.post("/payments/{key}/review", summary="Resolver revisão manual")
def review(key: UUID, decision: Review):
    with transaction(True) as db:
        if (
            db.execute(
                "UPDATE payments SET state=?,reason='Decisão manual' WHERE state='revisão' AND id=?",
                (decision.decision, str(key)),
            ).rowcount
            != 1
        ):
            raise HTTPException(409, "O pedido não aguarda revisão")
    return status(key)
