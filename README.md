# TODO Scheduler

Веб-планировщик задач, реализованный на Go.  
Проект представляет собой backend-приложение с REST API и готовым frontend.

Приложение позволяет:

- добавлять задачи
- редактировать задачи
- удалять задачи
- отмечать задачи выполненными
- поддерживать периодические задачи
- выполнять поиск по задачам
- использовать SQLite в качестве хранилища
- использовать JWT-аутентификацию
- запускаться в Docker

## Архитектура проекта

Frontend (`web/`)  
  
HTTP API (`pkg/api`)  
  
DB слой (`pkg/db`)  
↓ 
SQLite (`scheduler.db`)

### Стек технологий

- Go 1.24
- net/http
- database/sql
- SQLite (modernc.org/sqlite)
- JWT (HS256)
- Docker

## Реализованный функционал 

### API

- POST `/api/task`
- GET `/api/tasks`
- GET `/api/task?id=`
- PUT `/api/task`
- DELETE `/api/task?id=`
- POST `/api/task/done?id=`
- POST `/api/signin`

### Повторяющиеся задачи

Поддерживаются правила:

- `d N` — повтор через N дней
- `y` — ежегодно
- `w ...` — по дням недели
- `m ...` — по дням месяца

## Задания со звездочкой (Реализованы все задания со звездочкой)

Реализовано:

- Полная поддержка правил повторения (`w`, `m`)
- Поиск по задачам
- JWT-аутентификация
- Docker-образ

## Локальный запуск

### 1. Установить переменные окружения

```bash
export TODO_PORT=7540
export TODO_DBFILE=scheduler.db
export TODO_PASSWORD=12345
```

### 2. Запуск сервера

go run main.go

ИЛИ

go build -o todo
./todo

### 3. URL

http://localhost:7540/

## Запуск тестов 

go test ./tests

### Параметры для тестов

var Port = 7540
var DBFile = "../scheduler.db"
var FullNextDate = true
var Search = true
var Token = `ваш JWT токен`

## DOCKER

docker build -t todoapp .