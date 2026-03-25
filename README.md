[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/xR-tWBKa)

# Room Booking Service

Сервис бронирования переговорок. Go + PostgreSQL + Docker Compose.

## Запуск

```bash
docker compose up --build
```

Сервис доступен на `http://localhost:8080`.

## Команды

| Команда          | Описание                               |
|------------------|----------------------------------------|
| `make up`        | Запуск с зависимостями                 |
| `make down`      | Остановка                              |
| `make seed`      | Наполнить БД тестовыми данными         |
| `make test`      | Запустить тесты                        |
| `make coverage`  | Покрытие тестами                       |
| `make lint`      | Линтер (golangci-lint)                 |

## Авторизация

`POST /dummyLogin` с телом `{"role": "admin"}` или `{"role": "user"}` — возвращает JWT.

Фиксированные UUID для тестирования:
- admin: `00000000-0000-0000-0000-000000000001`
- user: `00000000-0000-0000-0000-000000000002`

Токен передаётся в заголовке: `Authorization: Bearer <token>`

## Принятые решения

### Генерация слотов: on-demand (ленивая)

При каждом `GET /rooms/{roomId}/slots/list?date=X`:
1. Проверяем расписание комнаты.
2. Если дата попадает в расписание — генерируем слоты (start→end, шаг 30 мин).
3. Сохраняем через `INSERT ... ON CONFLICT DO NOTHING` (идемпотентно).
4. Возвращаем только незанятые слоты.

**Почему не eager (при создании расписания):** 99.9% запросов — ближайшие 7 дней, они кешируются при первом обращении. Создавать тысячи слотов вперёд нет смысла.

### Стабильные UUID слотов

UUID генерируется детерминированно: `uuid.NewSHA1(NameSpaceOID, roomID+"|"+startISO)`.
Один и тот же слот всегда получает один и тот же UUID — бронирование по `slotId` работает корректно.

### Транзакция при бронировании

`CreateWithLock`: `BEGIN` → `SELECT ... FOR UPDATE` → `INSERT` → `COMMIT`.
Дополнительно — `UNIQUE INDEX ON bookings(slot_id) WHERE status = 'active'` — защита от race condition на уровне БД.

### Dummy-пользователи

Засеяны в миграции `000002` потому что `bookings.user_id` имеет FK на `users.user_id`.
Пароль `'$dummy$'` — невалидный bcrypt-хеш, войти через `/login` невозможно (намеренно).

### StartTime / EndTime как text

`pgx v5` не сканирует PostgreSQL `time without time zone` в `time.Time` нативно.
Хранение как `text ("HH:MM")` проще и точно соответствует формату API.

### Conference Link (дополнительное задание)

Бронирование создаётся в любом случае. Если конференс-сервис недоступен — `conferenceLink` остаётся `null` (best-effort). В продакшне нужна retry-логика или outbox pattern.
