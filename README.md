# Library Management API v2

Задание №4. Модули 12-15.

## О проекте

Я доработала API библиотеки из предыдущего задания: подключила PostgreSQL, добавила JWT, регистрацию, авторизацию и транзакции. Сохранила все 19 предыдущих endpoints и добавила 5 новых.

Технологии: Go, PostgreSQL, database/sql, pgx, net/http, JWT, bcrypt.

## Архитектура

- handlers: HTTP-запросы.
- services: бизнес-логика.
- repository: SQL-запросы.
- models: модели данных.
- database: подключение PostgreSQL.
- router: маршрутизация.
- middleware: логирование и авторизация.
- response: обработка ответов и ошибок.

Создала таблицы books, readers, loans и users. Использовала параметризованные запросы, PK, FK, NOT NULL, UNIQUE, CHECK и context.Context.

Сохранила ограничение на 5 выдач, срок выдачи 14 дней, проверку наличия книг, активности читателей, уникальности Email и запрет повторного возврата и удаления записей с активными выдачами.

Выдача и возврат выполняются через транзакции с COMMIT, ROLLBACK и FOR UPDATE. Статистика рассчитывается из PostgreSQL.

## Запуск

Установить Go 1.27.4 или совместимую новую версию и PostgreSQL.

```powershell
git clone https://github.com/nynforeva/library-management-api-v2.git
cd library-management-api-v2
$env:Path += ";C:\Program Files\PostgreSQL\18\bin"
psql -U postgres -h localhost -c "CREATE DATABASE library_db_v2;"
psql -U postgres -h localhost -d library_db_v2 -v ON_ERROR_STOP=1 -f migrations/001_init.sql
```

Настроить переменные окружения в PowerShell:

```powershell
$env:PGHOST = "localhost"
$env:PGPORT = "5432"
$env:PGUSER = "postgres"
$env:PGDATABASE = "library_db_v2"
$env:PGSSLMODE = "disable"
$secure = Read-Host "PostgreSQL password" -AsSecureString
$env:PGPASSWORD = [System.Net.NetworkCredential]::new("", $secure).Password
$env:JWT_SECRET = [guid]::NewGuid().ToString("N") + [guid]::NewGuid().ToString("N")
$env:PORT = "8080"
go mod download
go run ./cmd/server
```

Шаблон настроек находится в .env.example. Реальные секреты не загружаются в GitHub.

Сервер: http://localhost:8080

## Endpoints

| Метод | Endpoint | Доступ |
|---|---|---|
| GET | /api/books | USER, ADMIN |
| POST | /api/books | ADMIN |
| GET | /api/books/{id} | USER, ADMIN |
| PUT | /api/books/{id} | ADMIN |
| DELETE | /api/books/{id} | ADMIN |
| GET | /api/books/search | USER, ADMIN |
| GET | /api/readers | ADMIN |
| POST | /api/readers | ADMIN |
| GET | /api/readers/{id} | ADMIN |
| PUT | /api/readers/{id} | ADMIN |
| DELETE | /api/readers/{id} | ADMIN |
| GET | /api/readers/search | ADMIN |
| GET | /api/readers/{id}/loans | ADMIN |
| GET | /api/loans | ADMIN |
| POST | /api/loans | ADMIN |
| GET | /api/loans/{id} | ADMIN |
| PUT | /api/loans/{id}/return | ADMIN |
| GET | /api/loans/active | ADMIN |
| GET | /api/statistics | ADMIN |
| GET | /api/health | Public |
| GET | /api/health/db | Public |
| POST | /api/auth/register | Public |
| POST | /api/auth/login | Public |
| GET | /api/auth/me | USER, ADMIN |

## Примеры запросов

Регистрация: POST /api/auth/register

```json
{"username":"admin","email":"admin@example.com","password":"DemoLibrary123!"}
```

По умолчанию назначается USER. Пароли хранятся в виде bcrypt-хешей.

Для назначения ADMIN выполнить в отдельном терминале:

```powershell
psql -U postgres -h localhost -d library_db_v2
```

```sql
UPDATE users SET role = 'ADMIN' WHERE email = 'admin@example.com';
```

Вход: POST /api/auth/login

```json
{"email":"admin@example.com","password":"DemoLibrary123!"}
```

JWT содержит ID, роль и срок действия 1 час. Полученный result.token необходимо вставить в Authorization → Bearer Token в Postman.

Добавление книги: POST /api/books

```json
{"title":"Голодные игры","author":"Сьюзен Коллинз","year":2008,"genre":"Антиутопия","totalCopies":5}
```

Добавление читателя: POST /api/readers

```json
{"firstName":"Анна","lastName":"Иванова","email":"anna@example.com","age":21,"isActive":true}
```

Выдача: POST /api/loans

```json
{"bookId":1,"readerId":1}
```

Использовать реальные ID созданных записей.

Возврат: PUT /api/loans/{id}/return.

Пример ответа GET /api/health:

```json
{"statusCode":200,"isSuccess":true,"result":{"status":"UP"},"errorCode":null,"errorMessage":null}
```

## Результаты проверки

| № | Сценарий | Результат |
|---|---|---|
| 1 | Проверка сервера | 200 |
| 2 | Подключение PostgreSQL | 200 |
| 3 | Регистрация | 201 |
| 4 | Повторный Email | 409 |
| 5 | Успешный вход | 200, JWT |
| 6 | Неверный пароль | 401 |
| 7 | Отсутствие JWT | 401 |
| 8 | Некорректный JWT | 401 |
| 9 | Просроченный JWT | 401 |
| 10 | Просмотр книг USER | 200 |
| 11 | Добавление книги USER | 403 |
| 12 | Добавление книги ADMIN | 201 |
| 13 | Получение книги | 200 |
| 14 | Изменение и удаление | 200 |
| 15 | Перезапуск | Данные сохранены |
| 16 | Выдача книги | 201 |
| 17 | ROLLBACK | Изменения отменены |
| 18 | Конкурентная выдача | Одна успешная выдача |
| 19 | SQL-инъекция | Запрос безопасен |
| 20 | Статистика | 200, расчёты корректны |

Сценарии 9, 17 и 18 проверены автоматизированными тестами.

```powershell
go build ./...
go vet ./...
go test -v -count=1 ./...
```

Все команды выполнены успешно. Пройдено 13 проверок с учётом подтестов. Для интеграционных тестов необходимо настроить PostgreSQL и переменные окружения.

## Итог

Я сохранила функциональность предыдущего проекта, подключила PostgreSQL, реализовала транзакции и защиту API. Все выполненные проверки прошли успешно.
