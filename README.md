# Clean Architecture: Listagem de Orders (REST, gRPC e GraphQL)

Um único Use Case (`ListOrdersUseCase`) exposto simultaneamente por três interfaces de entrada diferentes — REST, gRPC e GraphQL — provando o desacoplamento da Clean Architecture.

## Como rodar

Pré-requisito: apenas [Docker](https://www.docker.com/) e Docker Compose instalados. Nenhum outro comando manual é necessário.

Na raiz do projeto:

```bash
docker compose up
```

Isso vai, automaticamente:

1. Subir o banco de dados MySQL.
2. Aguardar o banco ficar saudável (`healthcheck`) e, além disso, a própria aplicação tenta se reconectar em loop até o banco responder — cobrindo a condição de corrida na inicialização.
3. Aplicar as migrações (criação da tabela `orders`) ao subir a aplicação.
4. Iniciar os três servidores (REST, gRPC e GraphQL) simultaneamente.

## Portas dos serviços

| Serviço  | Protocolo | Porta   |
|----------|-----------|---------|
| REST     | HTTP      | `8000`  |
| gRPC     | gRPC      | `50051` |
| GraphQL  | HTTP      | `8080`  |

## Testando

O arquivo [`api.http`](./api.http) na raiz contém requisições prontas (compatível com a extensão *REST Client* do VS Code ou similar) para:

- Criar uma Order via REST (para popular o banco).
- Listar as Orders via REST.
- Listar as Orders via GraphQL.
- Um exemplo de chamada gRPC via `grpcurl`.

### REST

```bash
curl -X POST http://localhost:8000/order \
  -H "Content-Type: application/json" \
  -d '{"id":"1","price":100.5,"tax":10.0}'

curl http://localhost:8000/order
```

### GraphQL

Acesse `http://localhost:8080/query` no navegador para usar o GraphiQL, ou envie a query diretamente:

```bash
curl -X POST http://localhost:8080/query \
  -H "Content-Type: application/json" \
  -d '{"query":"query { listOrders { id price tax final_price } }"}'
```

### gRPC

O servidor expõe [reflection](https://github.com/grpc/grpc/blob/master/doc/server-reflection.md), então dá para chamar sem precisar do `.proto` localmente:

```bash
grpcurl -plaintext -d '{}' localhost:50051 pb.OrderService/ListOrders
```

## Arquitetura

```
cmd/ordersystem       → main.go: bootstrap (conexão com DB, migrações, sobe os 3 servidores)
internal/entity       → Order (regra de negócio) e OrderRepositoryInterface
internal/usecase      → CreateOrderUseCase e ListOrdersUseCase (independentes de infraestrutura)
internal/infra/database → implementação do repositório em MySQL
internal/infra/web     → handlers REST (net/http)
internal/infra/grpc    → .proto, código gerado (pb) e o serviço gRPC
internal/infra/graph   → schema e resolvers GraphQL
migrations             → migrações SQL (golang-migrate)
```

As três interfaces de entrada (REST, gRPC, GraphQL) chamam exatamente o mesmo `ListOrdersUseCase` — nenhuma delas conhece a outra, nem a implementação do banco de dados.

## Desenvolvimento local (sem Docker)

Requer Go 1.23+ e um MySQL acessível.

```bash
go run ./cmd/ordersystem
```

Variáveis de ambiente (com valores padrão entre parênteses): `DB_USER` (root), `DB_PASSWORD` (root), `DB_HOST` (localhost), `DB_PORT` (3306), `DB_NAME` (orders), `WEB_SERVER_PORT` (8000), `GRPC_SERVER_PORT` (50051), `GRAPHQL_SERVER_PORT` (8080).

### Regerando o código gRPC

O código gerado a partir de `internal/infra/grpc/pb/order.proto` já está commitado no repositório. Caso precise regerar:

```bash
buf generate internal/infra/grpc/pb
```
