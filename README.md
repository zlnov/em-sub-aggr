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

Что происходит:  
- поднимается PostgreSQL
- ждём healthcheck
- запускается приложение
- применяются миграции
- загружается seed

## Доступ к сервису
| Сервис         | URL                                          |
|----------------|----------------------------------------------|
| API            | http://localhost:8080                        |
| Swagger        | http://localhost:8080/swagger/index.html     |
| PostgreSQL     | localhost:5432                               |

## Swagger
Swagger генерируется командой:
```Bash
make swagger
```

И доступен после запуска сервиса:
```
/swagger/index.html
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
  "start_date": "2025-07",
  "end_date": "2026-01"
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
- Docker-first подход
