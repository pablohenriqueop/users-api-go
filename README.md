# users-api

API de produtos em Go, feita para estudo. Usa `net/http` da biblioteca padrão e SQLite (`modernc.org/sqlite`).

## Requisitos

- Go 1.27+

## Como rodar

Na raiz do projeto:

```bash
go run ./cmd/api
```

O servidor sobe em `http://localhost:8080` e cria o banco `products.db` se ele não existir.

## Configuração

| Variável        | Padrão        | Descrição               |
| --------------- | ------------- | ----------------------- |
| `PORT`          | `8080`        | Porta do servidor       |
| `DATABASE_PATH` | `products.db` | Arquivo do banco SQLite |

```bash
env PORT=9000 DATABASE_PATH=dev.db go run ./cmd/api
```

## Endpoints

| Método | Rota               | Descrição         | Respostas                  |
| ------ | ------------------ | ----------------- | -------------------------- |
| GET    | `/health`          | Status da API     | `200`                      |
| GET    | `/products`        | Lista os produtos | `200`, `500`               |
| GET    | `/products/{name}` | Busca por nome    | `200`, `404`, `500`        |
| POST   | `/products`        | Cria um produto   | `201`, `400`, `409`, `500` |

A busca e a checagem de nome duplicado não diferenciam maiúsculas de minúsculas.

```bash
curl -i -X POST http://localhost:8080/products \
  -d '{"name":"Amazfit","price":249.9,"stock":7}'
```

## Estrutura

```
cmd/api/           entrada da aplicação: configuração, rotas e servidor
internal/database/ abertura do banco e criação da tabela
internal/product/  modelo, handlers e repository de produtos
```

## Testes

```bash
go test ./...
```
