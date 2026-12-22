# Radar · Gateway de pagamentos

Laboratório de autorização assíncrona com FastAPI, Kafka e um motor de risco. Só entram valores fictícios e dois perfis de dispositivo. Nenhum dado de cartão é solicitado.

![Análises concluídas](docs/risco.png)

## Caminho da autorização

1. A tela cria um UUID por envio. `POST /payments` grava a ordem pendente em SQLite e responde 202. Um cliente pode repetir o mesmo UUID e conteúdo para consultar o resultado sem duplicar a ordem. Divergências retornam 409.
2. O worker publica o UUID no tópico `radar.orders.v1` e só registra o envio depois da confirmação do broker. A própria tabela guarda as pendências. Após 30 segundos sem decisão, o evento volta a ser elegível para envio.
3. O grupo `radar-risk-v1` lê o evento, decide sob transação e confirma o lote no Kafka. Se houver reentrega, apenas ordens ainda pendentes podem mudar. A entrega admite duplicatas.
4. O painel consulta as últimas 20 análises. Em revisão, o operador pode aprovar ou recusar uma única vez.

| Dispositivo | Abaixo de R$ 1.000 | A partir de R$ 1.000 |
| --- | --- | --- |
| Conhecido | 0 · aprovação | 55 · revisão |
| Novo | 45 · revisão | 100 · recusa |

Esta política é didática. A pontuação original fica registrada após uma decisão manual. A API aceita de 1 a 10.000.000 centavos inteiros.

![Pedido de autorização](docs/pedido.png)
![Revisão manual concluída](docs/decisao.png)

## Inicialização

Suba o Kafka local com `docker compose up -d`. O broker de demonstração usa a porta 9092 e criação automática de tópicos.

### Execução local

Com Python 3.12, na raiz do projeto, execute os comandos abaixo. A interface fica em [localhost:8000](http://localhost:8000).

```sh
python -m venv .venv
. .venv/bin/activate
pip install -r requirements.txt
uvicorn app:app --host 127.0.0.1 --port 8000
```

Use `python -m pytest -q` para executar os testes.

Em um segundo terminal, rode `.venv/bin/python worker.py` na mesma pasta. A variável `BROKER` permite mudar o endereço do Kafka. API e worker usam o mesmo arquivo `data/app.db`. Para desligar o broker, execute `docker compose down`.

Os testes exercitam os limites de pontuação, a janela de reenvio, a idempotência e a revisão única sem depender do broker. Para verificar a integração, envie os três cenários das capturas com o Kafka ligado e confira a mudança de pendente para a decisão. Ambiente de perfil único, com revisão aberta a qualquer cliente local.

## Contrato da API

Abra o [Swagger UI](http://localhost:8000/docs) com o serviço em execução ou consulte o [OpenAPI versionado](docs/openapi.json). A rota `GET /health` informa se o processo está ativo.

<details><summary>Visualizar o Swagger local</summary>

![Operações no Swagger UI](docs/swagger.png)

</details>
