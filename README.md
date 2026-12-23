# users-api

API de produtos em Go, feita para estudo, usando apenas a biblioteca padrão.

## Requisitos

- Go 1.27+

## Como rodar

```bash
go run .
```

O servidor sobe em `http://localhost:8080`.

## Endpoints

| Método | Rota               | Descrição         | Respostas           |
| ------ | ------------------ | ----------------- | ------------------- |
| GET    | `/health`          | Status da API     | `200`               |
| GET    | `/products`        | Lista os produtos | `200`               |
| GET    | `/products/{name}` | Busca por nome    | `200`, `404`        |
| POST   | `/products`        | Cria um produto   | `201`, `400`, `409` |

Exemplo de criação:

```bash
curl -i -X POST http://localhost:8080/products \
  -d '{"name":"Amazfit","price":249.9,"stock":7}'
```

## Testes

```bash
go test ./...
```

## Observação

Os dados ficam em um banco SQLite (`products.db`), criado na primeira execução.
