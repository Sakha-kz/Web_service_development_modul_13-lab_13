# CSE5032 · Модуль 13 · Лабораторная · Employee Management API

Сотрудники хранятся в employees. Фильтр по отделу выполняется в SQL. Статистика вычисляется через COUNT, COUNT с FILTER и AVG.

## Запуск в Windows

Понадобятся Go 1.22+, PostgreSQL и psql. Команды запускаются из этой папки.

1. Создай пустую базу `employee_db` в pgAdmin или выполни команду ниже. Если psql не в PATH, укажи полный путь к нему. На компьютере с этой работой он найден в `C:\Sakha\bin\psql.exe`.

   ```powershell
   psql -h localhost -U postgres -d postgres -c "CREATE DATABASE employee_db;"
   psql -h localhost -U postgres -d employee_db -v ON_ERROR_STOP=1 -f .\sql\init.sql
   ```

   SQL-скрипт запускается один раз для пустой базы. Он создаёт схему и начальные записи. При наличии таблиц повторно выполнять скрипт не нужно.

2. Задай строку подключения в текущем PowerShell. Пример использует локальную БД. Замени `PASSWORD` своим паролем. Спецсимволы пароля в URL нужно кодировать через `[uri]::EscapeDataString(...)`.

   ```powershell
   $env:DATABASE_URL = 'postgres://postgres:PASSWORD@127.0.0.1:5432/employee_db?sslmode=disable'
   go mod tidy
   go run .
   ```

3. Открой [http://localhost:8082/ui](http://localhost:8082/ui). Можно также использовать `requests.http` или Postman.

## Маршруты

| Метод | Путь | Операция | Успех |
| --- | --- | --- | --- |
| GET | `/employees` | Список | 200 |
| GET | `/employees/{id}` | Одна запись | 200 |
| POST | `/employees` | Добавление | 201 |
| PUT | `/employees/{id}` | Обновление | 200 |
| DELETE | `/employees/{id}` | Удаление | 204 |
| GET | `/employees?department=IT` | Фильтр по отделу | 200 |
| GET | `/employees/statistics` | Всего, активные и средняя зарплата | 200 |

Ошибки в полях и ID возвращают 400, отсутствующая запись — 404.


## Что показать на защите

Покажи отдел IT: в нём 3 исходных сотрудника. Открой статистику: всего 5, активных 5, средняя зарплата 446000. Добавь сотрудника, подставь его ID в PUT и измени зарплату или статус. Перезапусти Go-сервер и снова запроси запись, затем удали её.

Для демонстрации фактических записей открой Query Tool в pgAdmin для базы `employee_db` и выполни `SELECT * FROM employees ORDER BY id;`. Видны те же строки, что возвращает GET. Для библиотеки также можно выполнить `SELECT * FROM loans ORDER BY id;`.

## Файлы

- `main.go` — запуск, подключение `database/sql` с драйвером pgx, маршруты и HTTP-ответы.
- `catalog.go` — CRUD и параметризованные SQL-запросы.
- `sql/init.sql` — создание таблиц и начальные записи.
- `web.html` — таблица, сценарии запросов и фактические HTTP-ответы.
- `requests.http` — запросы для ручной проверки.
- `DESIGN_AND_ANSWERS.md` — разбор для защиты.

Подставляй ID из ответа POST вместо примерных ID. После перезапуска приложения подключись к той же базе и повтори GET. Таблицы живут в PostgreSQL независимо от процесса Go.
