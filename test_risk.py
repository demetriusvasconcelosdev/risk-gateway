from uuid import uuid4
from fastapi.testclient import TestClient
from app import app
from orders import pending, evaluate, settle, sent

c = TestClient(app)


def test_threshold():
    assert evaluate(99999, "conhecido")[1] == "aprovado"
    assert evaluate(100000, "conhecido")[1] == "revisão"
    assert evaluate(100000, "novo")[1] == "recusado"


def test_replay():
    key = str(uuid4())
    order = {"id": key, "cents": 2000, "device": "novo"}
    assert c.post("/payments", json=order).status_code == 202
    assert c.post("/payments", json=order | {"cents": 1}).status_code == 409
    assert key in pending(100)
    sent(key, 100)
    assert key not in pending(129)
    assert key in pending(130)
    assert settle(key) and not settle(key)
    url = "/payments/" + key + "/review"
    assert c.post(url, json={"decision": "aprovado"}).is_success
    assert c.post(url, json={"decision": "recusado"}).status_code == 409
    assert c.post("/payments", json=order).json()["state"] == "aprovado"
