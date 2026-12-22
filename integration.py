"""Teste HTTP ponta a ponta com a pilha local ativa."""

import json
import time
import uuid
from urllib.request import Request, urlopen
from urllib.error import HTTPError


def http(path="", data=None, status=200):
    req = Request(
        "http://127.0.0.1:8080/payments" + path,
        json.dumps(data).encode() if data else None,
        {"Content-Type": "application/json"},
    )
    try:
        with urlopen(req, timeout=4) as res:
            assert res.status == status
            return json.load(res)
    except HTTPError as exc:
        assert exc.code == status


key = str(uuid.uuid4())
order = {"id": key, "cents": 100000, "device": "conhecido"}
http("", order, 202)
http("", order | {"cents": 500}, 409)
for _ in range(40):
    if http("/" + key)["state"] == "revisão":
        break
    time.sleep(0.5)
else:
    raise TimeoutError("Decisão não recebida no Kafka")
review = "/" + key + "/review"
http(review, {"decision": "aprovado"})
http(review, {"decision": "recusado"}, 409)
assert http("", order, 202)["state"] == "aprovado"
print("OK · Kafka, idempotência e revisão única")
