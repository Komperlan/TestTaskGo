# Task Service

Сервис для управления задачами с HTTP API на Go.

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск через Docker Compose

```bash
docker compose up --build
```

После запуска сервис будет доступен по адресу `http://localhost:8080`.

Если `postgres` уже запускался ранее со старой схемой, пересоздай volume:

```bash
docker compose down -v
docker compose up --build
```

Причина в том, что SQL-миграции из каталога `migrations/` монтируются в `docker-entrypoint-initdb.d` и применяются только при инициализации пустого data volume.

## Swagger

Swagger UI:

```text
http://localhost:8080/swagger/
```

OpenAPI JSON:

```text
http://localhost:8080/swagger/openapi.json
```

## API

Базовый префикс API:

```text
/api/v1
```

Основные маршруты:

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`

## Периодичность задач

Для `POST /api/v1/tasks` и `PUT /api/v1/tasks/{id}` добавлено поле `recurrence`.

Если `recurrence` не передан, используется значение по умолчанию:

```json
{
  "type": "none"
}
```

Поддерживаемые типы:

- `none` — обычная задача без периодичности.
- `daily_every_n_days` — каждый `n`-й день (`every_n_days` > 0).
- `monthly_days` — в указанные числа месяца (`month_days` от 1 до 30).
- `specific_dates` — в конкретные даты (`dates` в формате `YYYY-MM-DD`).
- `month_day_parity` — по четности дня месяца (`day_parity`: `even` или `odd`).

Пример создания ежедневной задачи:

```bash
curl -X POST http://localhost:8080/api/v1/tasks \\
  -H "Content-Type: application/json" \\
  -d '{
    "title": "Обзвон пациентов",
    "description": "Ежедневная проверка самочувствия",
    "status": "new",
    "recurrence": {
      "type": "daily_every_n_days",
      "every_n_days": 1
    }
  }'
```

## Фильтрация задач по дате

Добавлен query-параметр `on_date`:

```text
GET /api/v1/tasks?on_date=2026-04-07
```

Сервис вернет задачи, которые подходят под правила периодичности на указанную дату.

## Принятые допущения

- Якорной датой для `daily_every_n_days` используется дата создания задачи (`created_at`, UTC).
- Для `none` задача считается подходящей для дат, начиная с даты создания (`created_at`).
- Для `monthly_days` разрешен диапазон только `1..30` (как в условии задания).
- Дубликаты в `month_days` и `dates` автоматически удаляются, значения сортируются.
- Для обратной совместимости: если в `PUT /api/v1/tasks/{id}` поле `recurrence` не передано, сохраняется существующая периодичность задачи.
