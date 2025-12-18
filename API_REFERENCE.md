# Справочник API и документация Swagger

## Обзор

Этот документ описывает все REST API эндпойнты для платформы IoT Telemetry & Analytics.

**Base URL:** `https://api.your-domain.com/api/v1`

**Аутентификация:** Все эндпойнты (кроме `/auth/register` и `/auth/login`) требуют JWT токен в заголовке `Authorization`.

```bash
Authorization: Bearer <ваш-jwt-токен>
```

---

## Содержание
1. [Аутентификация](#аутентификация)
2. [Устройства](#устройства)
3. [Телеметрия](#телеметрия)
4. [Пользователи](#пользователи)
5. [Здоровье и Мониторинг](#здоровье-и-мониторинг)

---

## Аутентификация

### Регистрация пользователя
**POST** `/auth/register`

```bash
curl -X POST https://api.your-domain.com/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "secure-password-123"
  }'
```

**Тело запроса:**
```json
{
  "email": "user@example.com",
  "password": "secure-password-123"
}
```

**Ответ:** `201 Created`
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "created_at": "2025-12-18T10:30:00Z"
}
```

**Коды состояния:**
- `201 Created` - Пользователь успешно зарегистрирован
- `400 Bad Request` - Неверный ввод (отсутствуют поля, слабый пароль)
- `409 Conflict` - Email уже существует

---

### Вход в систему
**POST** `/auth/login`

```bash
curl -X POST https://api.your-domain.com/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "secure-password-123"
  }'
```

**Тело запроса:**
```json
{
  "email": "user@example.com",
  "password": "secure-password-123"
}
```

**Ответ:** `200 OK`
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 86400,
  "user_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Коды состояния:**
- `200 OK` - Вход выполнен успешно
- `401 Unauthorized` - Неверные учетные данные
- `404 Not Found` - Пользователь не найден

---

### Проверка токена
**GET** `/auth/verify`

```bash
curl -X GET https://api.your-domain.com/api/v1/auth/verify \
  -H "Authorization: Bearer <токен>"
```

**Ответ:** `200 OK`
```json
{
  "valid": true,
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "expires_in": 3600
}
```

---

## Устройства

### Создание устройства
**POST** `/devices`

```bash
curl -X POST https://api.your-domain.com/api/v1/devices \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Temperature Sensor",
    "type": "sensor",
    "location": "Room 101"
  }'
```

**Тело запроса:**
```json
{
  "name": "Temperature Sensor",
  "type": "sensor",
  "location": "Room 101"
}
```

**Ответ:** `201 Created`
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440111",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Temperature Sensor",
  "type": "sensor",
  "token": "device_token_here_secret",
  "created_at": "2025-12-18T10:30:00Z"
}
```

---

### Получение устройств
**GET** `/devices`

```bash
curl -X GET "https://api.your-domain.com/api/v1/devices?limit=10&offset=0" \
  -H "Authorization: Bearer <token>"
```

**Параметры запроса:**
- `limit` (по умолчанию: 20) - Максимальное количество устройств
- `offset` (по умолчанию: 0) - Смещение для пагинации
- `type` (опционально) - Фильтр по типу устройства
- `status` (опционально) - Фильтр по статусу (активен, неактивен)

**Ответ:** `200 OK`
```json
{
  "data": [
    {
      "id": "660e8400-e29b-41d4-a716-446655440111",
      "name": "Temperature Sensor",
      "type": "sensor",
      "status": "active",
      "created_at": "2025-12-18T10:30:00Z"
    }
  ],
  "total": 5,
  "limit": 10,
  "offset": 0
}
```

---

### Получение устройства по ID
**GET** `/devices/{device_id}`

```bash
curl -X GET https://api.your-domain.com/api/v1/devices/660e8400-e29b-41d4-a716-446655440111 \
  -H "Authorization: Bearer <token>"
```

**Ответ:** `200 OK`
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440111",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Temperature Sensor",
  "type": "sensor",
  "status": "active",
  "last_seen": "2025-12-18T11:00:00Z",
  "created_at": "2025-12-18T10:30:00Z",
  "updated_at": "2025-12-18T11:00:00Z"
}
```

---

### Обновление устройства
**PUT** `/devices/{device_id}`

```bash
curl -X PUT https://api.your-domain.com/api/v1/devices/660e8400-e29b-41d4-a716-446655440111 \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Temperature Sensor - Updated",
    "status": "inactive"
  }'
```

**Ответ:** `200 OK`
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440111",
  "name": "Temperature Sensor - Updated",
  "status": "inactive",
  "updated_at": "2025-12-18T11:05:00Z"
}
```

---

### Удаление устройства
**DELETE** `/devices/{device_id}`

```bash
curl -X DELETE https://api.your-domain.com/api/v1/devices/660e8400-e29b-41d4-a716-446655440111 \
  -H "Authorization: Bearer <token>"
```

**Ответ:** `204 No Content`

---

## Телеметрия

### Отправка телеметрических данных
**POST** `/telemetry`

```bash
curl -X POST https://api.your-domain.com/api/v1/telemetry \
  -H "Authorization: Bearer <device_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "660e8400-e29b-41d4-a716-446655440111",
    "timestamp": "2025-12-18T11:00:00Z",
    "data": {
      "temperature": 22.5,
      "humidity": 45.2
    }
  }'
```

**Тело запроса:**
```json
{
  "device_id": "660e8400-e29b-41d4-a716-446655440111",
  "timestamp": "2025-12-18T11:00:00Z",
  "data": {
    "temperature": 22.5,
    "humidity": 45.2,
    "pressure": 1013.25
  }
}
```

**Ответ:** `202 Accepted`
```json
{
  "message": "Телеметрические данные получены",
  "trace_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

---

### Массовая отправка телеметрии
**POST** `/telemetry/batch`

```bash
curl -X POST https://api.your-domain.com/api/v1/telemetry/batch \
  -H "Authorization: Bearer <device_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "660e8400-e29b-41d4-a716-446655440111",
    "datapoints": [
      {
        "timestamp": "2025-12-18T11:00:00Z",
        "data": {"temperature": 22.5}
      },
      {
        "timestamp": "2025-12-18T11:01:00Z",
        "data": {"temperature": 22.6}
      }
    ]
  }'
```

**Ответ:** `202 Accepted`
```json
{
  "message": "Пакетные данные получены",
  "count": 2,
  "trace_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

---

### Получение телеметрических данных
**GET** `/telemetry`

```bash
curl -X GET "https://api.your-domain.com/api/v1/telemetry?device_id=660e8400-e29b-41d4-a716-446655440111&start=2025-12-18T00:00:00Z&end=2025-12-18T23:59:59Z" \
  -H "Authorization: Bearer <token>"
```

**Параметры запроса:**
- `device_id` (обязательно) - ID устройства для получения телеметрии
- `start` (обязательно) - Начальная временная метка (RFC3339)
- `end` (обязательно) - Конечная временная метка (RFC3339)
- `limit` (по умолчанию: 1000) - Максимальное количество записей
- `offset` (по умолчанию: 0) - Смещение для пагинации

**Ответ:** `200 OK`
```json
{
  "data": [
    {
      "id": "770e8400-e29b-41d4-a716-446655440222",
      "device_id": "660e8400-e29b-41d4-a716-446655440111",
      "timestamp": "2025-12-18T11:00:00Z",
      "data": {
        "temperature": 22.5,
        "humidity": 45.2
      }
    }
  ],
  "total": 1440,
  "limit": 1000,
  "offset": 0
}
```

---

## Пользователи

### Получение текущего пользователя
**GET** `/users/me`

```bash
curl -X GET https://api.your-domain.com/api/v1/users/me \
  -H "Authorization: Bearer <token>"
```

**Ответ:** `200 OK`
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "created_at": "2025-12-18T10:30:00Z",
  "device_count": 5
}
```

---

### Обновление профиля
**PUT** `/users/me`

```bash
curl -X PUT https://api.your-domain.com/api/v1/users/me \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "newemail@example.com"
  }'
```

**Ответ:** `200 OK`
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "newemail@example.com",
  "updated_at": "2025-12-18T11:05:00Z"
}
```

---

### Изменение пароля
**POST** `/users/me/password`

```bash
curl -X POST https://api.your-domain.com/api/v1/users/me/password \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "old_password": "old-password",
    "new_password": "new-secure-password"
  }'
```

**Ответ:** `200 OK`
```json
{
  "message": "Пароль успешно изменён"
}
```

---

## Здоровье и Мониторинг

### Проверка здоровья
**GET** `/health`

```bash
curl -X GET https://api.your-domain.com/health
```

**Ответ:** `200 OK`
```json
{
  "status": "healthy",
  "timestamp": "2025-12-18T11:05:00Z",
  "service": "sso-service",
  "uptime": "24h30m15s"
}
```

---

### Проверка готовности
**GET** `/ready`

```bash
curl -X GET https://api.your-domain.com/ready
```

**Ответ:** `200 OK` или `503 Service Unavailable`
```json
{
  "ready": true,
  "checks": {
    "database": "healthy",
    "redis": "healthy",
    "kafka": "healthy"
  }
}
```

---

### Метрики (Prometheus)
**GET** `/metrics`

```bash
curl -X GET https://api.your-domain.com/metrics
```

**Ответ:** Метрики в формате Prometheus
```
# HELP http_requests_total Общее количество HTTP запросов
# TYPE http_requests_total counter
http_requests_total 1234

# HELP http_request_duration_seconds Длительность HTTP запроса в секундах
# TYPE http_request_duration_seconds histogram
http_request_duration_seconds_bucket{le="0.005"} 100
```

---

## Ошибки

Все ошибки следуют этому формату:

```json
{
  "error": {
    "code": "INVALID_REQUEST",
    "message": "Понятное сообщение об ошибке",
    "details": {
      "field": "password",
      "reason": "too_weak"
    }
  },
  "trace_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

### Общие коды ошибок

| Код | Статус | Описание |
|------|--------|----------|
| `INVALID_REQUEST` | 400 | Неверные параметры запроса |
| `UNAUTHORIZED` | 401 | Отсутствует или невера аутентификация |
| `FORBIDDEN` | 403 | Недостаточно прав |
| `NOT_FOUND` | 404 | Ресурс не найден |
| `CONFLICT` | 409 | Ресурс уже существует |
| `RATE_LIMITED` | 429 | Слишком много запросов |
| `INTERNAL_ERROR` | 500 | Внутренняя ошибка сервера |
| `SERVICE_UNAVAILABLE` | 503 | Сервис временно недоступен |

---

## Ограничение частоты запросов

Все эндпойнты имеют ограничение на основе уровня пользователя:

- **Free**: 100 запросов/минуту
- **Pro**: 1000 запросов/минуту
- **Enterprise**: Без ограничений

Информация об ограничении в заголовках ответа:
```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1702893600
```

---

## Пагинация

Эндпойнты списков поддерживают пагинацию через параметры запроса:

```bash
curl "https://api.your-domain.com/api/v1/devices?limit=20&offset=40"
```

Ответ включает информацию о пагинации:
```json
{
  "data": [...],
  "total": 100,
  "limit": 20,
  "offset": 40
}
```

---

## OpenAPI/Swagger

Полная документация Swagger доступна по адресам:
- **Swagger UI:** `https://api.your-domain.com/swagger/index.html`
- **OpenAPI JSON:** `https://api.your-domain.com/openapi.json`
- **ReDoc:** `https://api.your-domain.com/redoc.html`



