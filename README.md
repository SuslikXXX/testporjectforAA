# ratesd — gRPC-сервис курса USDT

gRPC-сервис для получения курса USDT с биржи [Grinex](https://grinex.io). Рассчитывает ask/bid цены настраиваемыми методами и сохраняет результаты в PostgreSQL.

## Возможности

- **gRPC API**: `GetRates` для получения и сохранения курса USDT, `Health` для проверки работоспособности
- **Методы расчёта цены**:
  - `topN(N)` — цена на позиции N в стакане ордеров
  - `avgNM(N,M)` — среднее значение цен на позициях [N, M]
- **PostgreSQL** для хранения данных с автоматическими миграциями (goose)
- **OpenTelemetry** — распределённая трассировка (OTLP/gRPC экспортёр)
- **Prometheus** — метрики на `/metrics`
- **Структурированное логирование** через zap
- **Graceful shutdown** по SIGINT/SIGTERM

## Быстрый старт

```bash
git clone <repository-url>
cd ratesd
make build
docker-compose up -d
docker-compose run --rm --service-ports app ./app
```

После запуска сервиса можно взаимодействовать с ним через grpcurl:

```bash
# Проверка здоровья сервиса
grpcurl -plaintext localhost:50051 rates.v1.RatesService/Health

# Получить курс (метод по умолчанию из конфигурации)
grpcurl -plaintext -d '{}' localhost:50051 rates.v1.RatesService/GetRates

# Получить курс методом topN (позиция 0 — лучшая цена)
grpcurl -plaintext -d '{"method": 1, "n": 0}' localhost:50051 rates.v1.RatesService/GetRates

# Получить курс методом avgNM (среднее позиций 0-4)
grpcurl -plaintext -d '{"method": 2, "n": 0, "m": 4}' localhost:50051 rates.v1.RatesService/GetRates
```

Запуск unit-тестов:

```bash
make test
```

## Конфигурация

Все параметры задаются через флаги командной строки или переменные окружения. **Переменные окружения имеют приоритет над флагами.**

| Параметр | Флаг | Переменная окружения | По умолчанию |
|---|---|---|---|
| Порт gRPC | `--grpc-port` | `GRPC_PORT` | `50051` |
| Порт метрик | `--metrics-port` | `METRICS_PORT` | `9090` |
| DSN базы данных | `--database-dsn` | `DATABASE_DSN` | `postgres://rates:rates@localhost:5432/rates?sslmode=disable` |
| Базовый URL Grinex | `--grinex-base-url` | `GRINEX_BASE_URL` | `https://grinex.io` |
| Таймаут Grinex | `--grinex-timeout` | `GRINEX_TIMEOUT` | `10s` |
| Метод по умолчанию | `--default-method` | `DEFAULT_METHOD` | `topN` |
| N по умолчанию | `--default-n` | `DEFAULT_N` | `0` |
| M по умолчанию | `--default-m` | `DEFAULT_M` | `0` |
| OTLP эндпоинт | `--otlp-endpoint` | `OTLP_ENDPOINT` | `localhost:4317` |
| OTLP без TLS | `--otlp-insecure` | `OTLP_INSECURE` | `true` |
| Уровень логирования | `--log-level` | `LOG_LEVEL` | `info` |
| Путь к миграциям | `--migrations-dir` | `MIGRATIONS_DIR` | `migrations` |

### Примеры

```bash
# Через флаги
./app --grpc-port=50051 --database-dsn="postgres://user:pass@host:5432/db?sslmode=disable"

# Через переменные окружения
DATABASE_DSN="postgres://user:pass@host:5432/db?sslmode=disable" GRPC_PORT=50051 ./app
```

## Команды Makefile

| Команда | Описание |
|---|---|
| `make build` | Собрать бинарь `./app` |
| `make test` | Запустить unit-тесты с детектором гонок |
| `make lint` | Запустить golangci-lint |
| `make run` | Собрать и запустить приложение |
| `make docker-build` | Собрать Docker-образ |
| `make docker-up` | Запустить все сервисы через docker-compose |
| `make docker-down` | Остановить и удалить все контейнеры и тома |
| `make proto` | Перегенерировать Go-код из protobuf |

## Разработка

### Требования

- Go 1.25+
- [buf](https://buf.build/) (для генерации proto)
- [golangci-lint](https://golangci-lint.run/)
- Docker и Docker Compose

### Локальная разработка (без Docker)

```bash
# Запустить PostgreSQL
docker run -d --name rates-pg -p 5432:5432 \
  -e POSTGRES_USER=rates -e POSTGRES_PASSWORD=rates -e POSTGRES_DB=rates \
  postgres:17-alpine

# Собрать и запустить
make run
```

### Запуск тестов

```bash
make test
```

## Архитектура

```
cmd/ratesd/          — Точка входа, сборка зависимостей
internal/
  config/            — Парсинг конфигурации (флаги + env)
  domain/            — Основные типы и интерфейсы (без внешних зависимостей)
  grinex/            — HTTP-клиент биржи Grinex (resty)
  service/           — Бизнес-логика (расчёт цен, оркестрация)
  storage/postgres/  — Репозиторий PostgreSQL
  server/            — gRPC-обработчики и interceptor'ы
  telemetry/         — Логирование, трассировка, метрики
api/proto/           — Protobuf-определения
pkg/gen/             — Сгенерированный Go-код из proto
migrations/          — SQL-миграции (goose)
```

## Наблюдаемость

- **Метрики Prometheus**: `http://localhost:9090/metrics`
- **Jaeger UI**: `http://localhost:16686` (при использовании docker-compose)

## Справочник API

### RatesService

#### GetRates

Получает текущий курс USDT с биржи Grinex, рассчитывает ask/bid цены и сохраняет результат в БД.

**Запрос**:
- `method` — `PRICE_METHOD_UNSPECIFIED` (метод из конфига), `PRICE_METHOD_TOP_N` или `PRICE_METHOD_AVG_NM`
- `n` — Индекс позиции (с 0) для topN или начало диапазона для avgNM
- `m` — Конец диапазона (включительно) для avgNM

**Ответ**:
- `ask_price` — Рассчитанная цена ask (строка с десятичным числом)
- `bid_price` — Рассчитанная цена bid (строка с десятичным числом)
- `timestamp` — Метка времени биржи (unix-секунды)
- `method` — Использованный метод, например `"topN(0)"` или `"avgNM(0,4)"`

#### Health

Возвращает статус работоспособности сервиса, проверяя соединение с базой данных.
