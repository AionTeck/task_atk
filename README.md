# task_atk — Wallet App

Небольшой backend для управления кошельками: регистрация/логин по JWT и операции
пополнения/списания баланса. Go + Gin + PostgreSQL.

## Стек

- Go 1.26, [gin](https://github.com/gin-gonic/gin)
- PostgreSQL через `pgx/v5`, миграции — `goose`
- JWT (`golang-jwt/jwt`) + bcrypt для паролей
- Swagger (`swaggo`) для документации API
- `testify` для тестов
- Docker Compose + [Task](https://taskfile.dev) как раннер команд

## Структура

```
cmd/main.go              точка входа, сборка зависимостей
internal/
  domain/                 сущности, DTO, интерфейсы репозиториев/сервисов
  repository/             доступ к БД (pgx)
  service/                бизнес-логика
  handler/                gin-хендлеры
  middleware/auth/        JWT-миддлвара
  httputil/               маппинг доменных ошибок в HTTP-статусы
migrations/               SQL-миграции (goose)
deploy/                   Dockerfile'ы приложения и миграций
```

Слои общаются только через интерфейсы из `internal/domain` — это же и позволяет
легко мокать зависимости в тестах.

## Запуск

```bash
cp config.env.example config.env   # заполнить значения, минимум JWT_AUTH_SECRET
task up                            # поднимет postgres, накатит миграции, соберёт и запустит приложение
```

Приложение слушает `SERVER_PORT` (по умолчанию `8080`), swagger доступен на
`/swagger/index.html`.

Другие полезные команды:

```bash
task down          # остановить всё
task migrate       # накатить миграции вручную
task c -- <args>   # прямой проброс в docker compose, например task c -- logs -f application
```

## Переменные окружения

Смотри `config.env.example`. Важное:

- `JWT_AUTH_SECRET` / `JWT_TOKEN_TTL` — секрет и время жизни токена
- `PG_DATABASE_URL_INTERNAL` — строка подключения, которую использует само приложение (внутри docker-сети)
- `SERVER_PORT` / `SERVER_PORT_INTERNAL` — внешний/внутренний порт (для проброса в docker-compose)
- `SWAGGER_HOST` — хост:порт, который Swagger UI подставляет в примеры запросов (должен включать порт!)

## API

| Метод | Путь                             | Auth | Описание                      |
|-------|----------------------------------|------|--------------------------------|
| POST  | `/api/v1/auth/sign-up`           | —    | регистрация, возвращает JWT   |
| POST  | `/api/v1/auth/sign-in`           | —    | логин, возвращает JWT         |
| GET   | `/api/v1/my-wallet/`             | ✓    | кошелёк текущего пользователя |
| GET   | `/api/v1/wallets/:WALLET_UUID`   | ✓    | баланс кошелька по id         |
| POST  | `/api/v1/wallet`                 | ✓    | депозит/списание               |

Auth — заголовок `Authorization: Bearer <token>`.

## Конкурентность

`POST /api/v1/wallet` сериализует операции над одним кошельком через
`SELECT ... FOR UPDATE` в транзакции (`internal/repository/wallet/repository.go`) —
конкурентные депозиты/списания по одному `wallet_id` не теряют апдейты и не уводят
баланс в минус. У каждой операции есть таймаут (`PG_QUERY_TIMEOUT`, по умолчанию 5s)
на ожидание блокировки — чтобы обращение к "горячему" кошельку не висело бесконечно
и не забивало пул соединений `pgxpool` (лимиты — `PG_MAX_CONNS`/`PG_MIN_CONNS`).
На HTTP-сервере тоже выставлены таймауты (`SERVER_READ_TIMEOUT`/`WRITE`/`IDLE`) —
без них гарантия "ни одного 50x" держится только на удаче.

Доказательство — `internal/repository/wallet/repository_integration_test.go`
(см. раздел «Тесты» ниже): реальный Postgres, сотни горутин параллельно бьют по
одному кошельку, итоговый баланс проверяется до копейки.

## Тесты

```bash
go test ./...
```

Покрыт service-слой (`internal/service/*`), handler-слой (`internal/handler/*`)
и auth-миддлвара — везде через `testify/mock` на интерфейсах из `domain`, без
реальной БД и без поднятия HTTP-сервера (`httptest` + прямой вызов хендлеров).

Отдельно — интеграционный тест конкурентности на реальном Postgres
(testcontainers-go + goose-миграции из `migrations/`), спрятан за build tag,
чтобы обычный `go test ./...` не требовал Docker:

```bash
go test -tags=integration ./internal/repository/wallet/... -v
```
