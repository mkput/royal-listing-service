# Royal Listing API (Go + Fiber + PostgreSQL)

A small Go service that serves Royal listing (product) and bid data.

## Stack

- Go 1.25+
- [Fiber v2](https://gofiber.io) HTTP framework
- PostgreSQL via [pgx v5](https://github.com/jackc/pgx)

PostgreSQL is used instead of MongoDB/mock data so the API reads from a real database.

## Project structure

```
go-api/
├── cmd/api/main.go              # entry point: config, DB, wiring, server
├── internal/
│   ├── config/                  # env var loading
│   ├── database/                # pgx connection pool
│   ├── model/                   # Product, Bid structs
│   ├── repository/              # SQL queries
│   ├── service/                 # business logic (attach bids, not-found rules)
│   ├── handler/                 # HTTP handlers (parse request, write JSON)
│   └── router/                  # route registration
├── migrations/001_init.sql      # schema + seed data
└── docker-compose.yml           # local PostgreSQL
```

Request flow: `router → handler → service → repository → PostgreSQL`.

## Run

### 1. Start PostgreSQL

With Docker (schema and seed data load automatically on first start):

```bash
docker compose up -d
```

Or with an existing local PostgreSQL:

```bash
createdb royal_listing
psql -d royal_listing -f migrations/001_init.sql
```

### 2. Start the API

```bash
go run ./cmd/api
```

The server listens on `http://localhost:8080`.

## Environment variables

| Variable       | Default                                                     | Description                  |
|----------------|-------------------------------------------------------------|------------------------------|
| `PORT`         | `8080`                                                      | HTTP port                    |
| `DATABASE_URL` | `postgres://localhost:5432/royal_listing?sslmode=disable`   | PostgreSQL connection string |

When using `docker compose`, set the URL with credentials:

```bash
DATABASE_URL="postgres://postgres:postgres@localhost:5432/royal_listing?sslmode=disable" go run ./cmd/api
```

See `.env.example` for reference values.

## Endpoints

| Method | Path                                                | Description                       |
|--------|-----------------------------------------------------|-----------------------------------|
| GET    | `/health`                                           | Service and database health       |
| GET    | `/api/khawarilapitest/products`                     | All products with bid history     |
| GET    | `/api/khawarilapitest/products/:id/bid-history`     | Bid history for one product       |

### Examples

```bash
curl localhost:8080/health
# {"db":"up","status":"ok"}

curl localhost:8080/api/khawarilapitest/products
# [{"id":1,"name":"Vintage Rolex Submariner 5513","description":"...","startingBid":150000000,
#   "minBidAmount":5000000,"createdAt":"...","bidHistory":[{"id":3,"bidderName":"citra","amount":170000000,"createdAt":"..."}]}, ...]

curl localhost:8080/api/khawarilapitest/products/1/bid-history
# {"productId":1,"bids":[{"id":3,"bidderName":"citra","amount":170000000,"createdAt":"..."}, ...]}
```

Bids are ordered newest first. Amounts are integers (IDR, no decimals).

### Error responses

All errors use the shape `{"error": "message"}`.

| Case                         | Status |
|------------------------------|--------|
| Non-numeric product id       | 400    |
| Product does not exist       | 404    |
| Product exists, no bids      | 200 with `"bids": []` |
| Database unreachable (health)| 503    |
