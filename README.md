# Money Tracker

Personal finance API built with Go — track income, expenses, transfers, installment plans, saving goals, budgets, and get analytics insights across multiple books (wallets).

---

## Features

| Domain | Capabilities |
|---|---|
| **Auth** | Register / Login with PASETO v4 token |
| **Books** | Multi-book (wallet) support per user |
| **Categories** | Custom spending categories per book |
| **Accounts** | Cash, savings, and credit card accounts with balance tracking |
| **Transactions** | Income, expense, transfer, claim, and refund — all with atomic balance updates |
| **Installments** | Installment plans with automatic monthly payment and period tracking |
| **Budgets** | Period budgets (monthly/yearly) with category assignment and consumption tracking |
| **Saving Goals** | Saving goals with deposit / withdraw and progress tracking |
| **Analytics** | Cash flow, spending breakdown, net worth, credit card summary, saving goal velocity, claim exposure |

---

## Tech Stack

| Category | Library |
|---|---|
| Language | Go 1.24 |
| HTTP Framework | [Gin](https://github.com/gin-gonic/gin) |
| Database | PostgreSQL 17 |
| DB Driver | [pgx/v5](https://github.com/jackc/pgx) |
| Query Generation | [sqlc](https://sqlc.dev) |
| Dependency Injection | [google/wire](https://github.com/google/wire) |
| Authentication | [PASETO v4](https://github.com/aidanwoods/go-paseto) (local symmetric) |
| Decimal Arithmetic | [shopspring/decimal](https://github.com/shopspring/decimal) |
| Migrations | [golang-migrate](https://github.com/golang-migrate/migrate) |
| Testing | [testify](https://github.com/stretchr/testify) + [uber-go/mock](https://github.com/uber-go/mock) |

---

## Prerequisites

- Go 1.24+
- Docker & Docker Compose
- `sqlc` — `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`
- `wire` — `make wire-install`

---

## Getting Started

### 1. Configure environment

```sh
cp .env.example .env   # then fill in TOKEN_SYMMETRIC_KEY and ACCESS_TOKEN_DURATION
```

`.env` variables:

| Variable | Example | Description |
|---|---|---|
| `DB_SOURCE` | `postgresql://postgres:password@localhost:5432/money_tracker?sslmode=disable` | PostgreSQL DSN |
| `SERVER_ADDRESS` | `:8080` | HTTP listen address |
| `TOKEN_SYMMETRIC_KEY` | 32-byte hex string | PASETO signing key |
| `ACCESS_TOKEN_DURATION` | `24h` | Token TTL |

### 2. Start the database

```sh
make docker-db       # spin up PostgreSQL only
make createdb        # create the database
make migrate-up      # run all migrations
```

### 3. Run the API

```sh
make run
```

### 4. Run everything with Docker

```sh
docker compose up -d
```

This starts PostgreSQL, runs migrations, and launches the API on `:8080`.

---

## Development

```sh
make generate    # wire (DI) + sqlc (queries)
make wire        # regenerate DI files only
make sqlc        # regenerate sqlc files only
make tidy        # go mod tidy
make build       # compile to bin/api
```

---

## Testing

```sh
make test            # run all tests
make test-cover      # run all tests with coverage report
make test-service    # run service-layer tests with coverage
```

Service-layer coverage target: **≥ 80%** per package.

---

## API Reference

All endpoints except `/health` and `/api/v1/auth/**` require a `Authorization: Bearer <token>` header.

### Auth

```
POST /api/v1/auth/register
POST /api/v1/auth/login
```

### Books

```
POST   /api/v1/books
GET    /api/v1/books
GET    /api/v1/books/:book_id
PUT    /api/v1/books/:book_id
DELETE /api/v1/books/:book_id
```

### Categories

```
POST   /api/v1/books/:book_id/categories
GET    /api/v1/books/:book_id/categories
GET    /api/v1/books/:book_id/categories/:category_id
PUT    /api/v1/books/:book_id/categories/:category_id
DELETE /api/v1/books/:book_id/categories/:category_id
```

### Accounts

```
POST   /api/v1/books/:book_id/accounts
GET    /api/v1/books/:book_id/accounts
GET    /api/v1/books/:book_id/accounts/:account_id
PUT    /api/v1/books/:book_id/accounts/:account_id
DELETE /api/v1/books/:book_id/accounts/:account_id
```

### Transactions

```
POST /api/v1/books/:book_id/transactions          # body: type = income|expense|transfer|claim|refund
GET  /api/v1/books/:book_id/transactions
GET  /api/v1/books/:book_id/transactions/:transaction_id
```

### Installments

```
POST   /api/v1/books/:book_id/installments
GET    /api/v1/books/:book_id/installments
GET    /api/v1/books/:book_id/installments/:installment_id
POST   /api/v1/books/:book_id/installments/:installment_id/pay
DELETE /api/v1/books/:book_id/installments/:installment_id
```

### Budgets

```
POST   /api/v1/books/:book_id/budgets
GET    /api/v1/books/:book_id/budgets
GET    /api/v1/books/:book_id/budgets/:budget_id
PUT    /api/v1/books/:book_id/budgets/:budget_id
DELETE /api/v1/books/:book_id/budgets/:budget_id
POST   /api/v1/books/:book_id/budgets/:budget_id/categories
DELETE /api/v1/books/:book_id/budgets/:budget_id/categories/:category_id
```

### Saving Goals

```
POST   /api/v1/books/:book_id/saving-goals
GET    /api/v1/books/:book_id/saving-goals
GET    /api/v1/books/:book_id/saving-goals/:goal_id
PUT    /api/v1/books/:book_id/saving-goals/:goal_id
DELETE /api/v1/books/:book_id/saving-goals/:goal_id
POST   /api/v1/books/:book_id/saving-goals/:goal_id/deposit
POST   /api/v1/books/:book_id/saving-goals/:goal_id/withdraw
```

### Analytics

```
GET /api/v1/books/:book_id/analytics/cash-flow?period=monthly|yearly&from=YYYY-MM-DD&to=YYYY-MM-DD
GET /api/v1/books/:book_id/analytics/spending-breakdown?from=YYYY-MM-DD&to=YYYY-MM-DD
GET /api/v1/books/:book_id/analytics/net-worth
GET /api/v1/books/:book_id/analytics/credit-cards
GET /api/v1/books/:book_id/analytics/saving-goals
GET /api/v1/books/:book_id/analytics/claim-exposure
```

---

## Project Structure

```
cmd/api/              # Entry point + DI wiring (google/wire)
db/
├── migration/        # SQL migration files (golang-migrate)
└── query/            # sqlc input .sql files
internal/
├── adapter/db/       # pgxpool setup + ProvideQueries
├── config/           # Config loading (envconfig)
├── domain/           # Pure structs, repository interfaces, sentinel errors
├── handler/
│   ├── dto/          # Request/Response types + converters
│   ├── handler/      # Gin route handlers (one file per domain)
│   ├── middleware/   # PASETO auth middleware
│   └── response/     # Centralized error → HTTP status mapping
├── repository/
│   ├── db/           # sqlc-generated code (do not edit)
│   └── postgres/     # Repository implementations
└── service/          # Business logic (one package per domain)
pkg/
└── token/            # PASETO token maker
```

---

## Architecture Notes

- **Clean layered architecture**: handler → service → repository → DB
- **Service layer is DB-agnostic**: no pgx/SQL imports — only domain types
- **Atomic operations**: balance updates and transaction inserts run in a single PostgreSQL transaction, handled entirely within the repository layer
- **Dependency injection**: google/wire generates all wiring; run `make wire` after adding a new provider
- **Mock-friendly**: all repository and service interfaces are mocked with `mockgen` for unit testing
