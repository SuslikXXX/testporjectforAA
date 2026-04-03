# ratesd — USDT Exchange Rate gRPC Service

gRPC service that fetches USDT exchange rates from the [Grinex](https://grinex.io) exchange, calculates ask/bid prices using configurable methods, and persists results to PostgreSQL.

## Features

- **gRPC API**: `GetRates` to fetch and persist USDT rates, `Health` for service health checks
- **Price calculation methods**:
  - `topN(N)` — price at position N in the order book
  - `avgNM(N,M)` — average price over positions [N, M]
- **PostgreSQL** storage with automatic migrations (goose)
- **OpenTelemetry** distributed tracing (OTLP/gRPC exporter)
- **Prometheus** metrics at `/metrics`
- **Structured logging** with zap
- **Graceful shutdown** on SIGINT/SIGTERM

## Quick Start

```bash
git clone <repository-url>
cd ratesd
make build
docker-compose up -d
docker-compose run --rm --service-ports app ./app
```

After the service starts, you can interact with it using grpcurl:

```bash
# Health check
grpcurl -plaintext localhost:50051 rates.v1.RatesService/Health

# Fetch rates (uses server default method)
grpcurl -plaintext -d '{}' localhost:50051 rates.v1.RatesService/GetRates

# Fetch rates with topN method (position 0)
grpcurl -plaintext -d '{"method": 1, "n": 0}' localhost:50051 rates.v1.RatesService/GetRates

# Fetch rates with avgNM method (average of positions 0-4)
grpcurl -plaintext -d '{"method": 2, "n": 0, "m": 4}' localhost:50051 rates.v1.RatesService/GetRates
```

To run unit tests:

```bash
make test
```

## Configuration

All parameters can be set via CLI flags or environment variables. **Environment variables take precedence over flags.**

| Parameter | Flag | Env Variable | Default |
|---|---|---|---|
| gRPC port | `--grpc-port` | `GRPC_PORT` | `50051` |
| Metrics port | `--metrics-port` | `METRICS_PORT` | `9090` |
| Database DSN | `--database-dsn` | `DATABASE_DSN` | `postgres://rates:rates@localhost:5432/rates?sslmode=disable` |
| Grinex base URL | `--grinex-base-url` | `GRINEX_BASE_URL` | `https://grinex.io` |
| Grinex timeout | `--grinex-timeout` | `GRINEX_TIMEOUT` | `10s` |
| Default method | `--default-method` | `DEFAULT_METHOD` | `topN` |
| Default N | `--default-n` | `DEFAULT_N` | `0` |
| Default M | `--default-m` | `DEFAULT_M` | `0` |
| OTLP endpoint | `--otlp-endpoint` | `OTLP_ENDPOINT` | `localhost:4317` |
| OTLP insecure | `--otlp-insecure` | `OTLP_INSECURE` | `true` |
| Log level | `--log-level` | `LOG_LEVEL` | `info` |
| Migrations dir | `--migrations-dir` | `MIGRATIONS_DIR` | `migrations` |

### Example

```bash
# Using flags
./app --grpc-port=50051 --database-dsn="postgres://user:pass@host:5432/db?sslmode=disable"

# Using environment variables
DATABASE_DSN="postgres://user:pass@host:5432/db?sslmode=disable" GRPC_PORT=50051 ./app
```

## Makefile Commands

| Command | Description |
|---|---|
| `make build` | Build the application binary `./app` |
| `make test` | Run unit tests with race detector |
| `make lint` | Run golangci-lint |
| `make run` | Build and run the application |
| `make docker-build` | Build Docker image |
| `make docker-up` | Start all services with docker-compose |
| `make docker-down` | Stop and remove all containers and volumes |
| `make proto` | Regenerate protobuf Go code |

## Development

### Prerequisites

- Go 1.25+
- [buf](https://buf.build/) (for proto generation)
- [golangci-lint](https://golangci-lint.run/)
- Docker & Docker Compose

### Local Development (without Docker)

```bash
# Start PostgreSQL
docker run -d --name rates-pg -p 5432:5432 \
  -e POSTGRES_USER=rates -e POSTGRES_PASSWORD=rates -e POSTGRES_DB=rates \
  postgres:17-alpine

# Build and run
make run
```

### Running Tests

```bash
make test
```

## Architecture

```
cmd/ratesd/          — Application entry point, dependency wiring
internal/
  config/            — Configuration parsing (flags + env)
  domain/            — Core types and interfaces (zero dependencies)
  grinex/            — Grinex HTTP client (resty)
  service/           — Business logic (rate calculation, orchestration)
  storage/postgres/  — PostgreSQL repository
  server/            — gRPC handlers and interceptors
  telemetry/         — Logging, tracing, metrics setup
api/proto/           — Protobuf definitions
pkg/gen/             — Generated Go code from proto
migrations/          — SQL migrations (goose)
```

## Observability

- **Prometheus metrics**: `http://localhost:9090/metrics`
- **Jaeger UI**: `http://localhost:16686` (when using docker-compose)

## API Reference

### RatesService

#### GetRates

Fetches current USDT rates from Grinex, calculates ask/bid prices, and persists the result.

**Request**:
- `method` — `PRICE_METHOD_UNSPECIFIED` (use server default), `PRICE_METHOD_TOP_N`, or `PRICE_METHOD_AVG_NM`
- `n` — Position index (0-based) for topN, or range start for avgNM
- `m` — Range end (inclusive) for avgNM

**Response**:
- `ask_price` — Calculated ask price (decimal string)
- `bid_price` — Calculated bid price (decimal string)
- `timestamp` — Exchange timestamp (unix seconds)
- `method` — Method used, e.g. `"topN(0)"` or `"avgNM(0,4)"`

#### Health

Returns service health status by pinging the database.
