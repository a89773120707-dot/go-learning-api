# Прогресс — Go Architecture Course (myapp)

## Сессия 2026-06-02

### ✅ Задача 2: CLI-утилита с полной цепочкой

**Файлы:**
- `model/user.go` — структура `User{Name, Email}`
- `repo/user.go` — заглушка `FindAll()` возвращает []User
- `service/user.go` — `List()` делегирует repo
- `cmd/main.go` — собирает всё: repo → service → вывод

**Результат:** ✅ Компилируется, выводит `Anton <aaaa@bk.ru>` и `Anton1 <aaaa1@bk.ru>`

---

### ✅ Задача 3: Параллельная инициализация сервисов (WaitGroup)

**Файлы:**
- `model/init_result.go` — структура `InitResult{ServiceName, Err}`
- `repo/init_services.go` — 3 сервиса (User, Order, Notification) с `Init(ch chan<- InitResult)`
- `cmd/main.go` — 3 горутины + WaitGroup + отдельная горутина `wg.Wait() + close(ch)` + `range ch`

**Результат:** ✅ Компилируется, все 3 сервиса запускаются параллельно за ~1 секунду

**Решение пользователя (лучше моего каркаса):**
```go
// Без буфера — range читает сразу, отдельная горутина закрывает канал
ch := make(chan model.InitResult)  // ← не буферизованный
go func() {
    wg.Wait()
    close(ch)
}()
for result := range ch { ... }     // ← читает параллельно, нет дедлока
```

---

### ❌ Ошибки и точки роста

| Ошибка | Где | Что понял |
|--------|-----|-----------|
| `NewUserRepol()` — лишняя `l` | `repo/user.go` | Внимательнее с именами функций |
| `UserSErvice` — опечатка | `repo/init_services.go` | Копипаста → проверяй каждое имя |
| Все `Printf` говорили `[UserService]` | `repo/init_services.go` | Копипаста → меняй ВСЕ места |
| `NewNotificationService() *OrderService` | `repo/init_services.go` | Конструктор должен возвращать СВОЙ тип |
| Переменная `repo` перекрыла импорт | `cmd/main.go` | `repo := repo.NewUserRepo()` — имя переменной ≠ имя пакета |

---

### ✅ Задача 4: JSON-конфиг

**Файлы:**
- `configs/app.json` — конфиг: app_name, массив services (name + delay_ms)
- `model/config.go` — `ServiceConfig{Name, DelayMs int}`, `AppConfig{AppName, Services}`
- `repo/config.go` — `LoadConfig(path)` → os.ReadFile + json.Unmarshal
- `repo/init_services.go` — конструкторы принимают `delayMs`, структуры хранят, `Init()` использует `time.Duration(s.delayMs) * time.Millisecond`
- `cmd/main.go` — LoadConfig → цикл по cfg.Services → switch по имени → конструктор с задержкой

**Решение пользователя:**
- Вынес инлайн-интерфейс в `type Init interface{ Init(...) }` — читабельнее чем каркас
- Switch по имени сервиса + `default` с предупреждением
- `hasError` флаг + `os.Exit(1)` — корректная обработка ошибок

**Результат:** ✅ Компилится, запуск ~2.5 сек, все 3 сервиса параллельно с задержками из конфига

---

### ✅ Задача 5: Веб-сервер /users

**Файлы:**
- `cmd/main.go` — `http.NewServeMux()`, HandleFunc("/users", handler), json.NewEncoder(w).Encode
- handler: svc.List() → err → http.Error 500 → w.Header Content-Type → json.Encode

**Что работает:**
- Сервер на :8080, GET /users → JSON `[{"name":"Anton","email":"aaaa@bk.ru"},{"name":"Anton1","email":"aaaa1@bk.ru"}]`
- Теги `json:"name"` корректно мапят CamelCase → camelCase

**Результат:** ✅ Компилится, сервер отвечает JSON по /users

---

### Итог сессии 2026-06-04

| Задача | Статус | Время |
|--------|--------|-------|
| Задача 3: WaitGroup (продолжение) | ✅ | ~15 мин |
| Задача 4: JSON-конфиг | ✅ | ~40 мин |
| Задача 5: Веб-сервер /users | ✅ | ~20 мин |

**Итерация 1 — завершена.** Все 5 задач выполнены.

**Следующая сессия:** Итерация 2 — Health-эндпоинт, распаковка пакетов, или что указано в курсе.

---

## Сессия 2026-06-11

### ✅ Задача 1: Health endpoint `/health`

**Что сделал:**
- `start := time.Now()` ДО сервера (не внутри handler — иначе uptime = 0)
- JSON-ответ: `{"status":"OK","uptime_seconds": N}`
- `time.Since(start).Seconds()` → float64 (не Duration — иначе наносекунды в JSON)

**Файл:** `cmd/main.go` (позже → `server/server.go`)

---

### ✅ Задача 2: Graceful shutdown

**Что сделал:**
- `http.Server` явно (не `ListenAndServe`)
- `signal.Notify` — канал для Ctrl+C
- `go srv.ListenAndServe()` — в горутине, main не блокируется
- `<-stop` — ждём сигнал
- `context.WithTimeout(10s)` + `srv.Shutdown(ctx)` — ждём текущие запросы
- Проверка `http.ErrServerClosed` — не panic при graceful shutdown

---

### ✅ Задача 3: Middleware логирования

**Что сделал:**
- `logMiddleware(next) → handler` — обёртка «охранник + кассир»
- Засекает время ДО, вызывает `next`, логирует ПОСЛЕ
- `time.Now()` в middleware vs `time.Now()` в main — РАЗНЫЕ вещи (elapsed vs uptime)
- Обернул оба handler'ы: `/health` и `/users`

**Типичная ошибка:** `start` внутри handler (confused с uptime) — исправлено.

---

### ✅ Задача 4: Разбивка пакетов (server)

**Что сделал:**
- Создал `internal/server/server.go`
- Перенёс из `main.go`: mux, handler'ы, logMiddleware, signal, shutdown
- `type Server struct { svc, serverStart, addr }` — зависимости через конструктор
- `main.go` → 10 строк: repo → svc → server.New → srv.Run()
- `s.svc.List()` вместо `svc.List()` — поле структуры
- `s.serverStart` вместо `startServer` — поле структуры

**Ключевая идея:** `main` = СБОРКА (КТО), `server` = HTTP (КАК)

---

### ✅ Задача 5: Конфиг сервера

**Что сделал:**
- `app.json` → добавил `"server": {"port": 8080, "shutdown_timeout_sec": 10}`
- `model/config.go` → `ServerConfig{Port, ShutdownTimeoutSec}`
- `NewServer(svc, start, port, timeout)` — порт и таймаут из конфига
- `s.addr = fmt.Sprintf(":%d", port)` — не хардкод
- `time.Duration(s.shutdownTimeoutSec) * time.Second` — таймаут из конфига

**Типичная ошибка:** `jsin:"server"` вместо `json:"server"` — panic nil pointer — исправлено.

---

### ❌ Ошибки и точки роста (Итерация 2)

| Ошибка | Где | Что понял |
|--------|-----|-----------|
| `start` внутри handler | `/health` | Uptime = 0, время ДО handler |
| Функция внутри main | `logMiddleware` | Go: функции только на уровне пакета |
| `server := server.NewServer(...)` | main.go | Переменная перекрывает имя пакета |
| `jsin:` вместо `json:` | теги структур | Копипаста → проверяй теги |
| `svc` не видно из server.go | handler /users | Передай через конструктор: `s.svc` |
| `Respons` опечатка | struct имя | `Response` — не критично, но лучше правильно |

---

### Итог сессии 2026-06-11

| Задача | Статус |
|--------|--------|
| Задача 1: Health endpoint | ✅ |
| Задача 2: Graceful shutdown | ✅ |
| Задача 3: Middleware логирования | ✅ |
| Задача 4: Разбивка пакетов (server) | ✅ |
| Задача 5: Конфиг сервера | ✅ |

**Итерация 2 — завершена.** Все 5 задач выполнены.

**Итого пройдено:** Итерация 1 ✅ + Итерация 2 ✅

**Следующая:** Итерация 3 — Зависимости (DI, JWT, Config Provider)

---

## Сессия 2026-06-12

### ✅ Задача 1: Dependency Injection (DI)

**Что сделал:**
- `service/user.go` — интерфейс `UserFinder { FindAll() }`, поле `repo UserFinder` вместо `*repo.UserRepo`
- `server/server.go` — интерфейс `UserLister { List() }`, поле `svc UserLister` вместо `*service.UserService`
- Убрал импорт `repo` из `service/` — интерфейс не знает о реализации
- Убрал импорт `service` из `server/` — интерфейс не знает о реализации
- `cmd/main.go` — без изменений, `*repo.UserRepo` автоматически реализует `UserFinder`

**Ключевая идея:** Каждый уровень объявляет СВОЙ интерфейс. Service говорит «мне нужен FindAll», Server говорит «мне нужен List». Main собирает и подсунет реальное.

**Результат:** ✅ Компилируется, `/users` работает

---

### ✅ Задача 2: JWT middleware

**Файлы:**
- `server/jwt.go` — новый файл: `Claims{Username, Role, jwt.RegisteredClaims}`, `LoginHandler`, `JWTMiddleware`
- `server/server.go` — `/login` в mux, `/users` обёрнут в `s.JWTMiddleware(...)`
- `middleware-цепочка`: `logMiddleware(s.JWTMiddleware(usersHandler))`

**Что изучили:**
- JWT = данные + подпись. Сервер создаёт → клиент показывает → сервер ПЕРЕСЧИТЫВАЕТ подпись и проверяет
- `jwt.NewWithClaims` → `token.SignedString(секрет)` → строка
- `jwt.ParseWithClaims` → пересчитывает подпись, проверяет ExpiresAt, заполняет Claims
- `jwt.RegisteredClaims` — встраивание (без имени поля) → поля доступны напрямую: `claims.ExpiresAt`

**Типичная ошибка:** `jsin:"username"` вместо `json:"username"` — та же ошибка что в Итерации 2, исправлено.

**Тесты:**
| Тест | Ожидание | Результат |
|------|----------|-----------|
| `GET /health` без токена | 200 | ✅ `{"status":"OK"}` |
| `GET /users` без токена | 401 | ✅ `нет токена` |
| `POST /login admin/123` | токен | ✅ `eyJhbG...` |
| `GET /users` с токеном | 200 | ✅ `[{"name":"Anton"...}]` |

**Результат:** ✅ Все 4 теста пройдены, JWT работает

---

### ❌ Ошибки и точки роста (Итерация 3)

| Ошибка | Где | Что понял |
|--------|-----|-----------|
| `jsin:` вместо `json:` | `jwt.go:14` теги Claims | Копипаста → проверяй теги (уже было в Итерации 2!) |

---

### Итог сессии 2026-06-12

| Задача | Статус |
|--------|--------|
| Задача 1: DI (UserFinder, UserLister) | ✅ |
| Задача 2: JWT middleware | ✅ |
| Задача 3: Config provider | ⏹️ |

**Итого пройдено:** Итерация 1 ✅ + Итерация 2 ✅ + Итерация 3: 2/3 задач

**Следующая:** Итерация 3, Задача 3 — Config provider ИЛИ рефакторинг на Вариант Б (единый файл интерфейсов)

---

## Сессия 2026-06-26

### ✅ Тесты — продолжение

**Шаг 4 — Test GET /users без токена → 401**

- [x] Создан тест `TestUsersWithoutToken`
- [x] Убран `io.ReadAll(rr.Body)` — он "съедал" body перед `.String()`
- [x] Убраны `return` после `t.Fatalf` (мёртвый код)
- [x] Добавлены `t.Logf` для отладки статуса и body
- [x] `go test ./internal/server/ -v` — PASS

**Шаг 5 — Login helper**

- [x] Создана функция `loginHelper(t *testing.T, handler http.Handler) string`
- [x] `t.Helper()` для корректного указания ошибки в тесте
- [x] POST /login с JSON-телом → парсинг токена → возврат
- [x] `go test ./internal/server/ -v` — PASS

---

### Итог сессии 2026-06-26

| Шаг | Статус |
|-----|--------|
| Шаг 1: Extract Routes() | ✅ |
| Шаг 2: Fake User Service | ✅ |
| Шаг 3: Test GET /health | ✅ |
| Шаг 4: Test GET /users без токена → 401 | ✅ |
| Шаг 5: Login helper | ✅ |
| Шаг 6: Test POST /login | ⏹️ следующий |
| Шаг 7: Test GET /users с токеном | ⏹️ |
| Шаг 8: Test GET /dashboard без токена → 401 | ⏹️ |
| Шаг 9: Test GET /dashboard с токеном | ⏹️ |

**Следующая сессия:** продолжить с Шага 6 — Test POST /login (200 OK, non-empty token)

### ✅ Задача 3: Config Provider

**Что сделал:**
- `model/interfaces.go` — интерфейс `ConfigProvider { GetConfig() (*AppConfig, error) }`
- `repo/config.go` — `FileConfigProvider{path}`, `NewFileConfigProvider()`, `GetConfig()` → вызывает `LoadConfig(p.path)`
- `cmd/main.go` — `repo.LoadConfig(...)` → `repo.NewFileConfigProvider(...).GetConfig()`

**Ключевая идея:** Интерфейс = ЧТО (дай конфиг), реализация = КАК (из файла). Можно подставить мок для тестов.

**Результат:** ✅ Компилируется, сервер запускается, `/users` и `/health` работают

---

### Итог сессии 2026-06-12

| Задача | Статус |
|--------|--------|
| Задача 1: DI (UserFinder, UserLister) | ✅ |
| Задача 2: JWT middleware | ✅ |
| Задача 3: Config Provider | ✅ |

**Итерация 3 — завершена.** Все 3 задачи выполнены.

**Итого пройдено:** Итерация 1 ✅ + Итерация 2 ✅ + Итерация 3 ✅

**Следующая:** Итерация 4 — API (Pagination, Dashboard, Финализация)

---

## Сессия 2026-06-13

### ✅ Задача 1: Pagination

**Файлы:**
- `model/pagination.go` — `PageMeta{Page, Limit, Total, Pages}`, `PaginatedResponse{Data, Meta}`
- `server/server.go` — handler `/users`: query params `?page=N&limit=M`, фильтрация slice, meta, ответ `PaginatedResponse`

**Что изучили:**
- Query params: `r.URL.Query().Get("page")` → `strconv.Atoi` → дефолты (page=1, limit=1)
- Фильтрация slice: `start = (page-1)*limit`, `end = start+limit`, защита `start >= total → []`, `end > total → end = total`
- `pages = (total + limit - 1) / limit` — целочисленный ceil
- Пустой slice `[]model.User{}` → JSON `[]`, `nil` → JSON `null`

**Тесты (curl):**
| Тест | Ожидание | Результат |
|------|----------|-----------|
| Без параметров | page=1, limit=1, data=[Anton], pages=2 | ✅ |
| page=1, limit=1 | data=[Anton] | ✅ |
| page=2, limit=1 | data=[Anton1] (второй) | ✅ |
| page=3, limit=1 | data=[] (пусто) | ✅ |
| page=0, limit=1 | page=0 → дефолт 1 | ✅ |
| Без токена | 401 `нет токена` | ✅ |

**Результат:** ✅ Все 6 тестов пройдены

---

### ⏹️ Клиент для сервера (в процессе)

**Файлы:**
- `cmd/client/client.go` — `Client{baseUrl, token, httpClient}`, `NewClient()`, `Login()`, `GetUsers()`
- `cmd/client/main.go` — Login → GetUsers → fmt.Println

**Что изучили:**
- HTTP-клиент: `http.NewRequest`, `httpClient.Do`, `io.ReadAll`, `json.Unmarshal`
- Авторизация: `Authorization: Bearer <token>`
- Токен от сервера приходит как JSON-строка в кавычках → `json.NewDecoder().Decode(&token)` для распарсивания

**Готово:**
- [x] Client struct + NewClient
- [x] Login() — POST /login, сохранение токена
- [x] GetUsers(page, limit) — GET /users, парсинг PaginatedResponse
- [ ] PrintUsers() — красивый вывод на экран
- [ ] main loop — листание страниц

---

### ❌ Ошибки и точки роста (Итерация 4)

| Ошибка | Где | Что понял |
|--------|-----|-----------|
| `Timeout: 10` (наносекунды) | `client.go` | `time.Duration` в наносекундах → `10 * time.Second` |
| `io.ReadAll(req.Body)` вместо `resp.Body` | `Login()` | Читал свой запрос вместо ответа сервера |
| Нет `return` после проверки статуса | `Login()` | Код продолжался с nil токеном |
| Хардкод `?page=1&limit=10` | `GetUsers()` | Параметры функции не использовались в URL |
| `fmt.Errorf("...%v", err)` при `err == nil` | `GetUsers()` | Запрос прошёл, err=nil, нужно `resp.Status` |
| Токен в кавычках `"eyJ..."` | `Login()` | Сервер возвращает JSON-строку → `json.Decode(&token)` |

---

### Итог сессии 2026-06-13

| Задача | Статус |
|--------|--------|
| Задача 1: Pagination | ✅ |
| Задача 2: Dashboard | ⏹️ не начато |
| Задача 3: Финализация | ⏹️ не начато |
| Клиент: Login + GetUsers | ✅ |
| Клиент: PrintUsers + loop | ⏹️ в процессе |

**Итого пройдено:** Итерация 1 ✅ + Итерация 2 ✅ + Итерация 3 ✅ + Итерация 4: 1/3 задач

**Следующая:** Итерация 4, Задача 2 — Dashboard ИЛИ клиент PrintUsers

---

## Сессия 2026-06-27

### ✅ HTTP-тесты — завершение

**Шаг 6 — Test POST /login** — ⏭️ пропущен (loginHelper уже тестирует логин)

**Шаг 7 — Test GET /users с токеном → 200**

- [x] Создан тест `TestUsersWithToken`
- [x] Fake сервис с 2 пользователями (Anton, Anton1)
- [x] Токен через `loginHelper(t, handler)`
- [x] Запрос `GET /users` + `Authorization: Bearer <token>`
- [x] Assert: `rr.Code == 200`
- [x] Assert: декодирование `model.PaginatedResponse`
- [x] Assert: `resp.Meta.Total == len(svc.users)` (2)
- [x] Assert: `len(resp.Data) == 1` (pagination limit=1)
- [x] Assert: `resp.Data[0].Name == "Anton"`, `resp.Data[0].Email == "aaaa@bk.ru"`
- [x] `go test ./internal/server/ -v -run TestUsersWithToken` — PASS

**Шаг 8 — Test GET /dashboard без токена → 401**

- [x] Создан тест `TestDashboardWithoutToken`
- [x] Запрос `GET /dashboard` без Authorization
- [x] Assert: `rr.Code == 401`
- [x] Assert: `strings.Contains(body, "нет токена")`
- [x] `go test ./internal/server/ -v -run TestDashboardWithoutToken` — PASS

**Шаг 9 — Test GET /dashboard с токеном → 200**

- [x] Создан тест `TestDashboardWithToken`
- [x] Fake сервис с 2 пользователями
- [x] Токен через `loginHelper(t, handler)`
- [x] Запрос `GET /dashboard` + `Authorization: Bearer <token>`
- [x] Assert: `rr.Code == 200`
- [x] Assert: декодирование `model.DashboardResponse`
- [x] Assert: `resp.Status == "OK"`
- [x] Assert: `resp.Users.Total == len(svc.users)` (2)
- [x] Assert: `len(resp.Users.Preview) == 2` (≤3 → все)
- [x] `go test ./internal/server/ -v -run TestDashboardWithToken` — PASS

**Все HTTP-тесты — итог:**

| Тест | Статус |
|------|--------|
| `TestHelth` | ✅ |
| `TestUsersWithoutToken` | ✅ |
| `TestUsersWithToken` | ✅ |
| `TestDashboardWithoutToken` | ✅ |
| `TestDashboardWithToken` | ✅ |

---

### ✅ Клиент — завершение

**Файлы:**
- `cmd/client/client.go` — `Client{baseUrl, token, httpClient}`, `NewClient()`, `Login()`, `GetUsers()`, `DashboardGet()`, `PrintUsers()`
- `cmd/client/client.go` (main) — Login → цикл по страницам → Dashboard

**Что работает:**
- Login → POST /login → токен сохранён
- GetUsers → GET /users?page=N&limit=1 → 4 страницы (Anton..Anton3)
- PrintUsers → красивый вывод: страница, страницы, лимит, total
- DashboardGet → status=OK, total=4, preview=3 (лимит ≤3 работает)

**Результат:** ✅ Компилируется, клиент подключается к серверу, все endpoint'ы работают

---

### Итог сессии 2026-06-27

| Задача | Статус |
|--------|--------|
| HTTP-тесты: все 5 тестов | ✅ |
| Клиент: PrintUsers + цикл | ✅ |
| Клиент: DashboardGet | ✅ |

**Итерация 4 — завершена.** Все задачи выполнены.

**Итого пройдено:** Итерация 1 ✅ + Итерация 2 ✅ + Итерация 3 ✅ + Итерация 4 ✅

**Следующая:** Финализация — рефакторинг, cleanup, обновление PLAN.md
