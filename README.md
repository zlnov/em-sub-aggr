# Subscription Aggregator API

REST API сервис для управления подписками пользователей и расчёта стоимости подписок за период.

## Возможности
- Создание подписки пользователя
- Получение подписки по ID
- Обновление и удаление подписок
- Список подписок (по пользователю или всех)
- Агрегация стоимости подписок за период
- PostgreSQL хранение данных
- Автоматические миграции
- Swagger документация API
- Dockerized запуск (1 команда)

## Архитектура
Проект построен по слоям:
```
cmd/                — entrypoint приложения
internal/
  domain/           — бизнес-сущности
  service/          — бизнес-логика
  repository/       — доступ к БД (pgx)
  transport/http/   — HTTP слой (chi)
migrations/         — SQL миграции
scripts/            — seed данные
docs/               — swagger генерация
```
- Разделение бизнес-логики и инфраструктуры
- Чистая работа через интерфейсы (repository → service → transport)
- Явная нормализация бизнес-данных (дат)
- Минимизация логики в HTTP слое
- Postgres как источник истины

## Технологии
- Go 1.22+
- PostgreSQL 16
- pgx v5
- Chi router
- Zerolog
- Swagger (swaggo)
- Docker + Docker Compose

## Быстрый старт
1. Клонирование
```Bash
git clone <repo>
cd em-sub-aggr
```
2. Подготовка окружения
```Bash
make setup
```
3. Запуск проекта
```Bash
make bootstrap
```
```text
  Что произойдет:  
  - поднимается PostgreSQL
  - ждём healthcheck
  - запускается приложение
  - применяются миграции
  - загружается seed
```

## Доступ к сервису
| Сервис         | URL                                          |
|----------------|----------------------------------------------|
| Swagger        | http://localhost:8080/swagger/index.html     |
| PostgreSQL UI  | через psql (docker compose exec)             |

## Проверка работы сервиса (рекомендуется)
Swagger-файлы уже сгенерированы, и сервис готов к проверке.

Повторная генерация Swagger требуется только при изменении HTTP API (контрактов ручек или DTO).

Скрипты и команды Bash, приведённые ниже, рассчитаны на работу с параметрами окружения по умолчанию, заданными в `.env.example`.

### Проект содержит несколько способов валидации корректности работы:**  

### 1. Swagger UI (проверка API)

Самый простой способ проверить API:

http://localhost:8080/swagger/index.html

Позволяет:
- создавать подписки
- проверять ответы API
- тестировать агрегацию
- видеть контракт API без Postman/curl

### 2. Demo-скрипт (end-to-end сценарий)
Автоматический сценарий проверки:  
Вызов командой:
```bash
make demo
```
Расположение:
```bash
./scripts/demo.sh
```
Что делает скрипт:
- Создаёт тестовую подписку
- Запрашивает список подписок пользователя
- Выполняет агрегацию за период
- Выполняет агрегацию по сервису
- Выводит результаты в консоль

Назначение:
- быстрая проверка после запуска проекта
- демонстрация бизнес-логики
- тестирования API

### 3. Прямой доступ к базе данных (PostgreSQL)
Можно проверить данные напрямую обращаясь к базе данных:
```bash
docker compose exec postgres psql -U pguser -d aggregator
```
Примеры запросов:
```bash
SELECT * FROM subscriptions;
```
```bash
SELECT user_id, service_name, start_date, end_date
FROM subscriptions
ORDER BY start_date;
```

## Swagger

Swagger генерируется командой:
```Bash
make swagger
```

## API Endpoints

### Создать подписку
```http
POST /subscriptions
```
```Json
{
  "service_name": "Netflix",
  "price": 500,
  "user_id": "uuid",
  "start_date": "07-2025",
  "end_date": "01-2026"
}
```

### Получить подписку
```http
GET /subscriptions/{id}
```

### Список подписок
```http
GET /subscriptions?user_id=<optional>
```
- без user_id → все подписки  
- с user_id → только пользователя. 

### Агрегация стоимости
```http
GET /subscriptions/aggregate?user_id=...&start_date=07-2025&end_date=02-2026
```

## Seed данные
Загрузка тестовых данных:
```Bash
make seed
```

## Docker
### Запуск всех сервисов
```Bash
make up
```
### Остановка
```Bash
make down
```
### Логи
```Bash
make logs
```

## Миграции
Миграции выполняются автоматически при старте приложения.  
Ручной запуск (если нужно):
```Bash
goose up
```

### Makefile команды
```Bash
make setup       # создать .env
make bootstrap   # полный запуск системы
make up          # docker compose up
make down        # docker compose down
make logs        # логи контейнеров
make seed        # заполнение БД
make swagger     # генерация swagger
make run         # локальный запуск go
make demo        # автоматический сценарий проверки
```

## Бизнес-логика
- Подписка = месячная сущность (YYYY-MM-01)
- Цена считается помесячно
- Агрегация считает количество месяцев × price
- end_date может быть NULL (активная подписка)

## Особенности реализации
- PostgreSQL + pgx pool
- Graceful shutdown HTTP сервера
- Unique constraint: (user_id, service_name)
- Нормализация дат до первого числа месяца
- Swagger через swaggo

