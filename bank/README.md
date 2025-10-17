# Mini Sistema Bancario (Go + MVC + ACID + SQLite)

Requisitos cumplidos:
- MVC: `controller` (HTTP), `service` (lógica de negocio), `repository` (acceso a datos), `models` (POO/domain models).
- ACID: operaciones `deposit`, `withdraw`, `transfer` usan transacciones con `BEGIN IMMEDIATE` para serializar escrituras.
- SQL: SQLite; esquema creado por migraciones en `internal/db/migrate`.
- Go: Módulo con `go-chi`, `sqlx`, `modernc.org/sqlite`, `envconfig`.

## Ejecutar

1) Instalar Go 1.21+ y asegurarse que `go` está en PATH.
2) Desde `bank/`:

```bash
go mod tidy
go run ./cmd/server
```

Variables de entorno (opcional):
- `BANK_HTTP_ADDR` (por defecto `:8080`)
- `BANK_DB_PATH` (por defecto `bank.sqlite`)

## Endpoints

- POST `/accounts/` { "owner": "Alice" }
- GET `/accounts/{id}`
- POST `/accounts/{id}/deposit` { "amountCents": 1000, "description": "inicio" }
- POST `/accounts/{id}/withdraw` { "amountCents": 500 }
- POST `/accounts/transfer` { "fromId": 1, "toId": 2, "amountCents": 200 }

Respuestas son JSON. Cantidades en centavos (int64) para evitar flotantes.
