# Radar · Gateway de pagamentos

Laboratório de autorização assíncrona com Go, NestJS, Kafka e um motor de risco. Só entram valores fictícios e dois perfis de dispositivo. Nenhum dado de cartão é solicitado.

![Análises concluídas](docs/risco.png)

## Caminho da autorização

1. A tela cria um UUID por envio. `POST /payments` grava a ordem pendente no PostgreSQL e responde 202. Um cliente pode repetir o mesmo UUID e conteúdo para consultar o resultado sem duplicar a ordem. Divergências retornam 409.
2. O gateway publica a ordem no tópico `radar.orders` e só registra o envio depois da confirmação do broker. A própria tabela guarda as pendências. Após 30 segundos sem decisão, o evento volta a ser elegível para envio.
3. O grupo `radar-risk` lê o evento e grava a decisão por UUID com Prisma. A publicação em `radar.decisions` precede a confirmação do consumo. Se houver reentrega, apenas ordens ainda pendentes podem mudar. A entrega admite duplicatas.
4. O painel consulta as últimas 20 análises. Em revisão, o operador pode aprovar ou recusar uma única vez.

| Dispositivo | Abaixo de R$ 1.000 | A partir de R$ 1.000 |
| --- | --- | --- |
| Conhecido | 0 · aprovação | 55 · revisão |
| Novo | 45 · revisão | 100 · recusa |

Esta política é didática. A pontuação original fica registrada após uma decisão manual. A API aceita de 1 a 10.000.000 centavos inteiros.

![Pedido de autorização](docs/pedido.png)
![Revisão manual concluída](docs/decisao.png)

## Limites do domínio

O [gateway Go/Chi](gateway/main.go) depende dos casos de uso de [autorização](gateway/application/service.go). O agregado [Payment](gateway/domain/payment.go) valida a entrada e governa a transição de revisão. O repositório PostgreSQL confirma essa transição com uma atualização condicional para evitar duas revisões concorrentes.

No contexto de antifraude, o [domínio TypeScript](fraud/src/domain.ts) calcula o risco sem depender de NestJS, Prisma ou Kafka. O caso de uso [Analyze](fraud/src/application.ts) depende de uma porta de decisões. O consumidor NestJS liga essa porta ao Prisma. As tabelas de pagamentos e decisões são separadas no mesmo banco de laboratório.

## Executar localmente

Use Go 1.27, Node.js 22, npm, Make e Docker Compose. Rode um projeto por vez, pois as portas do laboratório são compartilhadas. As credenciais do Compose são exclusivas para desenvolvimento local.

1. Execute `docker compose up -d`. Aguarde a inicialização do banco e dos demais contêineres. Acompanhe com `docker compose logs`.
2. Execute `make setup` para instalar dependências e compilar, depois `make test` para os testes de Go e TypeScript.
3. Em terminais separados, na raiz, execute `make service`, `make core` e `make web`, nessa ordem. Aguarde cada serviço iniciar antes do próximo.
4. Abra o [frontend Next.js](http://127.0.0.1:3000), o [Swagger UI](http://127.0.0.1:3000/docs) ou o [contrato OpenAPI](docs/openapi.json). O frontend encaminha `/api` para a porta 8080.
5. Com a pilha ativa e uma base de testes nova, execute `make integration` com Python 3.12. O teste cria registros fictícios. Para parar, interrompa os três processos e execute `docker compose down`.

![Operações disponíveis no Swagger](docs/swagger.png)

Implementação autoral de estudo, restrita a localhost e sem autenticação de usuários. O frontend é uma aplicação React com TypeScript. Os testes de integração usam apenas a biblioteca padrão do Python.
