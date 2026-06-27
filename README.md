# myapp

![Go](https://img.shields.io/badge/Go-1.25.5-blue)
![Tests](https://img.shields.io/badge/tests-5%20passed-success)
![Project](https://img.shields.io/badge/project-learning-lightgrey)

Учебный Go-проект — HTTP-сервер с REST API, JWT-авторизацией, pagination и HTTP-клиентом.

Демонстрирует архитектуру Go-приложения: разделение на слои (cmd → server → service → repo → model), dependency injection через интерфейсы, middleware-цепочки, graceful shutdown.

## Quick Start

```bash
# Сервер
go run ./cmd/main.go

# Тесты
go test ./...

# Клиент (в другом терминале)
go run ./cmd/client/client.go
```

## Технологии

| Компонент | Используется |
|-----------|-------------|
| Язык | Go 1.25.5 |
| HTTP-сервер | `net/http` |
| JWT | `github.com/golang-jwt/jwt/v5` |
| JSON | `encoding/json` |
| Graceful shutdown | `context`, `os/signal` |
| Тестирование | `net/http/httptest`, `testing` |
| Конфигурация | JSON (`configs/app.json`) |

## Архитектура

```
cmd/main.go
    │
    ├── repo.NewUserRepo()
    ├── service.NewUserService(repo)
    └── server.NewServer(service) → srv.Run()
            │
            └── internal/server
                    ├── Routes() → mux
                    ├── /login      → LoginHandler
                    ├── /health     → health handler
                    ├── /users      → JWTMiddleware → users handler (pagination)
                    └── /dashboard  → JWTMiddleware → DashboardHandler
                            │
                            └── internal/service → UserService.List()
                                    │
                                    └── internal/repo → UserRepo.FindAll()
                                            │
                                            └── internal/model → User, Config, Pagination, Dashboard
```

**Принципы:**
- Каждый слой объявляет свой интерфейс (DI)
- `main` — только сборка зависимостей
- Сервер не знает о реализации repo
- Middleware-цепочка: `logMiddleware(JWTMiddleware(handler))`

## Структура проекта

```
myapp/
├── cmd/
│   ├── main.go              # Точка входа сервера
│   └── client/
│       └── client.go        # HTTP-клиент (login, users, dashboard)
├── internal/
│   ├── model/               # Структуры данных и интерфейсы
│   │   ├── user.go          # User
│   │   ├── config.go        # AppConfig, ServerConfig
│   │   ├── interfaces.go    # ConfigProvider
│   │   ├── pagination.go    # PageMeta, PaginatedResponse
│   │   ├── dashboard.go     # DashboardResponse
│   │   └── init_result.go   # InitResult
│   ├── repo/                # Слой данных
│   │   ├── user.go          # UserRepo (заглушка, 4 пользователя)
│   │   ├── config.go        # FileConfigProvider, LoadConfig
│   │   └── init_services.go # Сервисы инициализации (CLI)
│   ├── service/             # Бизнес-логика
│   │   └── user.go          # UserService (делегирование repo)
│   └── server/              # HTTP-слой
│       ├── server.go        # Server, Run(), Routes()
│       ├── jwt.go           # LoginHandler, JWTMiddleware, DashboardHandler
│       └── server_test.go   # 5 unit-тестов
├── configs/
│   └── app.json             # Конфигурация сервера и сервисов
└── go.mod
```

## Конфигурация

Файл: `configs/app.json`

| Параметр | Тип | Описание |
|----------|-----|----------|
| `app_name` | string | Имя приложения |
| `server.port` | int | Порт HTTP-сервера (8080) |
| `server.shutdown_timeout_sec` | int | Таймаут graceful shutdown (10) |
| `services[].name` | string | Имя сервиса |
| `services[].delay_ms` | int | Задержка инициализации (мс) |

## Запуск сервера

```
go run ./cmd/main.go
```

Сервер запускается на порту из конфига (по умолчанию `:8080`). Завершение — Ctrl+C (graceful shutdown с ожиданием текущих запросов).

## Запуск клиента

```
go run ./cmd/client/client.go
```

Клиент выполняет:
1. `POST /login` → получает JWT-токен
2. Цикл по страницам `GET /users?page=N&limit=1` → выводит пользователей
3. `GET /dashboard` → выводит сводку

## API Endpoints

| Method | Endpoint | Auth | Описание |
|--------|----------|:---:|---|
| `POST` | `/login` | ❌ | Аутентификация. Тело: `{"login":"admin","password":"123"}`. Ответ: JWT token (string) |
| `GET` | `/health` | ❌ | Статус сервера. Ответ: `{"status":"OK","uptime_seconds":N}` |
| `GET` | `/users?page=N&limit=M` | ✅ | Список пользователей с pagination. Ответ: `PaginatedResponse{data, meta}` |
| `GET` | `/dashboard` | ✅ | Агрегация. Ответ: `DashboardResponse{status, uptime_seconds, users{total, preview}}` |

**Query-параметры `/users`:**

| Параметр | По умолчанию | Описание |
|----------|-------------|----------|
| `page` | 1 | Номер страницы |
| `limit` | 1 | Записей на странице |

## Авторизация

Сервер использует JWT (JSON Web Tokens) с алгоритмом HS256.

**Публичные эндпоинты** (без токена): `/login`, `/health`

**Защищённые эндпоинты** (Bearer-токен): `/users`, `/dashboard`

**Учётные данные:**
- Login: `admin`
- Password: `123`

**Получение токена:**
```
POST /login
Content-Type: application/json

{"login":"admin","password":"123"}
```

**Использование токена:**
```
GET /users
Authorization: Bearer <token>
```

Токен содержит claims: `username`, `role`, `expiresAt` (24 часа).

## Пример работы

```
POST /login                          → JWT token
GET /users?page=1&limit=1            → Anton (страница 1 из 4)
GET /dashboard                       → status: OK, total: 4, preview: 3
```

## Тестирование

Запуск всех тестов:

```
go test ./...
```

Подробный запуск server-тестов:

```
go test ./internal/server/ -v
```

| Тест | Что проверяет |
|------|--------------|
| `TestHealth` | `GET /health` → 200, status="OK", uptime ≥ 0 |
| `TestUsersWithoutToken` | `GET /users` без токена → 401 |
| `TestUsersWithToken` | `GET /users` с токеном → 200, pagination, данные |
| `TestDashboardWithoutToken` | `GET /dashboard` без токена → 401 |
| `TestDashboardWithToken` | `GET /dashboard` с токеном → 200, total, preview |

Тесты используют `httptest.ResponseRecorder` и fake-реализацию `UserLister` — без сетевого взаимодействия.

## Что реализовано

- HTTP-сервер с mux-маршрутизацией
- JWT-аутентификация (login → token → middleware)
- Middleware-цепочка (логирование + авторизация)
- Pagination с query-параметрами
- Dashboard с агрегацией данных
- Graceful shutdown (signal + context timeout)
- JSON-конфигурация (порт, таймауты)
- Dependency injection через интерфейсы
- HTTP-клиент (login, pagination, dashboard)
- Unit-тесты сервера (httptest)

## Навыки, которые демонстрирует проект

- **Архитектура Go** — разделение на пакеты, dependency injection, интерфейсы
- **net/http** — mux, handler'ы, middleware, query params, статус-коды
- **JWT** — создание, подпись, валидация, claims
- **Graceful shutdown** — signal handling, context timeout, server.Shutdown()
- **Тестирование** — httptest, fake-зависимости, table-driven assert'ы
- **Конфигурация** — JSON-парсинг, интерфейс ConfigProvider
- **HTTP-клиент** — авторизация, pagination, JSON decode
