# FEA360 Backend (Go)

Backend сервер FEA360 на Go - высокопроизводительный микросервисный бэкенд для платформы валютного контроля и обмена.

## Структура проекта

```
backend-go/
├── cmd/server/          # Точка входа
├── internal/
│   ├── config/          # Конфигурация
│   ├── domain/          # Domain модели
│   ├── repository/      # Data access layer
│   ├── service/         # Business logic
│   ├── transport/       # HTTP, gRPC, NATS, WebSocket
│   ├── middleware/      # HTTP middleware
│   ├── client/          # Внешние API клиенты
│   └── wire/            # Dependency Injection
├── pkg/
│   ├── dto/             # Data Transfer Objects
│   └── errors/          # Error types
├── migrations/          # Migration scripts
└── deployments/        # Docker configs
```

## Запуск

### Локально

```bash
go run cmd/server/main.go
```

### Docker

```bash
docker compose up -d
```

### Smoke-проверка (Postman)

После запуска сервисов можно выполнить автоматический smoke-прогон коллекции Postman:

```bash
make smoke
```

Скрипт вызывает `scripts/run_smoke.sh`, который использует `newman`. Убедитесь, что установлен `newman` (`npm install -g newman`) и что коллекция расположена по пути `docs/postman_collection.json` (опционально окружение `docs/postman_environment.json`).

## Конфигурация

Настройки через environment variables:

- `PORT` - HTTP порт (default: 30001)
- `MONGODB_URL` - MongoDB connection string
- `REDIS_URL` - Redis connection string
- `NATS_URL` - NATS connection string
- `S3_ENDPOINT` - MinIO/S3 endpoint
- `AWS_ACCESS_KEY_ID` - S3 access key
- `AWS_SECRET_ACCESS_KEY` - S3 secret key
- `BUCKET_NAME` - S3 bucket name
- `SECRET_KEY` - Secret key для шифрования файлов
- `JWT_SECRET` - JWT secret для аутентификации

### Балансы

ENV для провайдера балансов:

- `BALANCE_PROVIDER` = `MOCK` | `NATS` | `MONGO` | `HTTP` (по умолчанию `MOCK`)
- `BALANCE_CACHE_TTL` — TTL кэша, например `300s`
- Для `NATS`: `NATS_URL`, `BALANCE_NATS_SUBJECT` (если не настроено — fallback к MOCK)
- Для `MONGO`: `BALANCE_MONGO_COLLECTION` (если не настроено — fallback к MOCK)
- Для `HTTP`: `BALANCE_HTTP_URL`, `BALANCE_HTTP_TOKEN` (если не настроено — fallback к MOCK)

### Currency providers

Дополнительные переменные для модуля валют:

```
OPEX_API_KEY=your-openexchangerates-key
CRYPTO360_API_KEY=your-crypto360-key
```

Пояснения:
- `OPEX_API_KEY` — ключ OpenExchangeRates (база USD).
- `CRYPTO360_API_KEY` — ключ Crypto360 (USDT).

## Health Checks

- `GET /health` - Общий health check
- `GET /health/live` - Liveness probe
- `GET /health/ready` - Readiness probe
- `GET /metrics` - Prometheus метрики
- `GET /fea360/swagger` - Swagger UI (liveness check)

### Тесты API (Postman)

См. `docs/testing.md` для прогонов всех папок коллекции.

## API Endpoints

### FormPayment
- `GET /api/1.0/form-payment` - Список заявок
- `POST /api/1.0/form-payment` - Создать заявку
- `GET /api/1.0/form-payment/:_id` - Получить заявку
- `PATCH /api/1.0/form-payment/:_id/form` - Обновить заявку
- `PUT /api/1.0/form-payment/:_id/cancel` - Отменить заявку

### Account
- `GET /api/1.0/account` - Получить текущий аккаунт
- `PATCH /api/1.0/account` - Обновить аккаунт

### Organization
- `GET /api/1.0/organization` - Список организаций
- `POST /api/1.0/organization` - Создать организацию
- `GET /api/1.0/organization/fetch-by-inn` - Получить данные из Kontur API

### File
- `POST /api/1.0/file-store/upload` - Загрузить файл
- `GET /api/1.0/file-store/preview/private/:_id` - Предпросмотр файла

## Технологии

- **Fiber v2** - HTTP framework
- **MongoDB** - Database
- **Redis** - Cache & Queue
- **NATS** - Message queue (RPC)
- **gRPC** - RPC для новых интеграций
- **Gorilla WebSocket** - WebSocket
- **Wire** - Dependency Injection
- **Zap** - Logging

## Архитектура

Проект следует принципам Clean Architecture и DDD:

- **Domain Layer** - бизнес-модели и правила
- **Application Layer** - use cases и orchestration
- **Infrastructure Layer** - внешние зависимости (DB, API, очереди)
- **Presentation Layer** - HTTP/gRPC/WebSocket handlers

## Важно

- Реализована фабрика провайдеров balance, по умолчанию используется MOCK.
- Для подключения NATS/Mongo/HTTP достаточно передать параметры (env), но сами адаптеры ещё не написаны: жду конкретику по источнику.
- Базовая логика уже есть: обновление HS-кодов, агрегированные показатели и простая подсказка провайдеров.
- Полноценная матрица (статусы ok/semi_ok/not_ok/none с учётом страны/банка, импорт Excel) пока не реализована — нужны формат данных и правила от вас.

## Тестирование

- **testing.md** - автоматизированные проверки (Postman/Newman, `make smoke`, `go test`)
- **smoke-check.md** - чеклист ручного смоук-тестирования (предусловия, эндпоинты, ожидаемые ответы)

## Разработка

### Требования

- Go 1.25+
- MongoDB 5.0+
- Redis 7+
- NATS 2.9+
- MinIO / S3

### Запуск в режиме разработки

```bash
# Запустить зависимости
docker compose up -d redis mongodb nats minio

# Запустить сервер локально
go run cmd/server/main.go
```

### Сборка

```bash
go build -o bin/server ./cmd/server
```

### Тестирование

```bash
# Unit тесты
go test ./...

# API тесты (Postman)
make test-api

# Критичные API тесты
make test-api-critical

# Smoke тесты
make smoke
```

## Production

### Docker

```bash
# Собрать образ
docker build -t fea360-backend:latest .

# Запустить
docker compose up -d
```

### Kubernetes

См. директорию `deployments/k8s/` для манифестов Kubernetes.

## Мониторинг

- **Prometheus metrics** - `/metrics`
- **Health checks** - `/health`, `/health/live`, `/health/ready`
- **Structured logging** - JSON формат (Zap)

## Лицензия

Proprietary - FEA360 Platform
