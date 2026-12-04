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
├── cmd/
│   ├── api/main.go              # entry point: config, DB, wiring, server
│   └── seed/main.go             # seeder command
├── internal/
│   ├── config/                  # env var loading
│   ├── database/                # pgx connection pool
│   ├── model/                   # Product, Bid structs
│   ├── repository/              # SQL queries
│   ├── service/                 # business logic (attach bids, not-found rules)
│   ├── handler/                 # HTTP handlers (parse request, write JSON)
│   ├── router/                  # route registration
│   └── seeder/                  # creates tables + generates products and bids
├── migrations/001_init.sql      # table schema (embedded into the seeder)
├── Makefile                     # run, seed, build commands
└── docker-compose.yml           # local PostgreSQL
```

Request flow: `router → handler → service → repository → PostgreSQL`.

## Run

Run `make` to list all commands.

### 1. Start PostgreSQL

With Docker:

```bash
make db-up
```

Or create the database on an existing local PostgreSQL:

```bash
make db-create
```

### 2. Seed the database

```bash
make seed          # creates tables, then inserts products and bids
make seed-reset    # wipes products and bids, then seeds again
```

The seeder is written in Go (`internal/seeder`). It creates the tables if they
don't exist, then inserts 8 products and 27 bids in one transaction. Plain
`make seed` skips a database that already has products.

Generated bids follow auction rules: each bid beats the previous highest by at
least `minBidAmount`, the same bidder never bids twice in a row, and bids are
dated after the listing. A fixed random seed makes every run produce the same
amounts and bidders. One product has no bids, to show the empty case.

### 3. Start the API

```bash
make run
```

The server listens on `http://localhost:8080`.

### Without make

```bash
go run ./cmd/seed          # add -reset to wipe and reseed
go run ./cmd/api
```

## Environment variables

| Variable       | Default                                                     | Description                  |
|----------------|-------------------------------------------------------------|------------------------------|
| `PORT`         | `8080`                                                      | HTTP port                    |
| `DATABASE_URL` | `postgres://localhost:5432/royal_listing?sslmode=disable`   | PostgreSQL connection string |

When using Docker, pass the URL with credentials:

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/royal_listing?sslmode=disable"
make seed
make run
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
#   "minBidAmount":5000000,"createdAt":"...","bidHistory":[{"id":5,"bidderName":"fajar","amount":205000000,"createdAt":"..."}]}, ...]

curl localhost:8080/api/khawarilapitest/products/1/bid-history
# {"productId":1,"bids":[{"id":5,"bidderName":"fajar","amount":205000000,"createdAt":"..."}, ...]}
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
