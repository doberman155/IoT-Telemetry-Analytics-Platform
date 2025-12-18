# 🌐 IoT Telemetry & Analytics Platform

**Платформа для сбора, обработки и анализа телеметрических данных из IoT-устройств в реальном времени.**

---

## 📋 Содержание
- [О проекте](#о-проекте)
- [Архитектура](#архитектура)
- [Технологический стек](#технологический-стек)
- [Структура проекта](#структура-проекта)
- [Быстрый старт](#быстрый-старт)
- [Сервисы](#сервисы)
- [API](#api)
- [Развертывание](#развертывание)
- [Мониторинг](#мониторинг)

---

## 📖 О проекте

**IoT Telemetry & Analytics Platform** — это высоконагруженная система для:
- 📊 **Сбора данных** с IoT-устройств (датчики температуры, GPS, и т.д.)
- ⚡ **Обработки в реальном времени** потоков телеметрии
- 🔐 **Аутентификации и управления доступом** через SSO
- 📈 **Хранения и анализа** больших объемов исторических данных
- 📉 **Мониторинга и алертинга** системы

### Основные возможности:
✅ Микросервисная архитектура  
✅ Потоковая обработка данных через Kafka  
✅ Кэширование в Redis  
✅ Аналитика в ClickHouse  
✅ gRPC для внутреннего взаимодействия  
✅ JWT-аутентификация  
✅ Docker Compose для локальной разработки  

---

## 🏗️ Архитектура

```
┌─────────────┐         ┌─────────────┐         ┌──────────────┐
│   Devices   │         │  Web UI     │         │  Admin Panel │
│  (IoT)      │────────▶│  (Users)    │────────▶│              │
└─────────────┘         └─────────────┘         └──────────────┘
       │                       │                        │
       │ HTTP/gRPC            │ HTTP/gRPC              │ HTTP/gRPC
       ▼                       ▼                        ▼
┌──────────────────────────────────────────────────────────────┐
│                    Ingestion Service                         │
│  ├─ Приём токена устройства                                │
│  ├─ Валидация данных                                       │
│  └─ Отправка в Kafka                                       │
└────────────┬───────────────────────────────────────────────┘
             │
             │ Kafka Topic: telemetry
             ▼
    ┌────────────────┐
    │   Kafka Broker │  (буферизация)
    └────────────────┘
             │
             │ Consume
             ▼
    ┌────────────────────────┐
    │   Processor Service    │
    │  ├─ Парсинг данных     │
    │  ├─ Агрегация          │
    │  └─ Обогащение         │
    └──────────┬─────────────┘
               │
    ┌──────────┴──────────┐
    │                     │
    ▼                     ▼
┌──────────┐      ┌─────────────────────┐
│  Redis   │      │  ClickHouse         │
│ (Real    │      │  (История данных)   │
│ -time)   │      │  (Аналитика)        │
└──────────┘      └─────────────────────┘
    │                     │
    │                     │
    └──────────┬──────────┘
               │
               ▼
       ┌──────────────────┐
       │  Grafana/Dashb.  │
       │  (Визуализация)  │
       └──────────────────┘
```

---

## 🛠️ Технологический стек

| Компонент | Технология | Назначение |
|-----------|------------|-----------|
| **Язык** | Go 1.25.0 | Основной язык разработки |
| **Web Framework** | Chi v5 | REST API |
| **Масс-очередь** | Kafka | Буферизация потока данных |
| **БД (метаданные)** | PostgreSQL 15 | Хранение пользователей и устройств |
| **Кэш** | Redis 7 | Real-time состояние устройств |
| **Аналитика** | ClickHouse 23.8 | OLAP хранилище для истории |
| **RPC** | gRPC/Protobuf | Внутреннее взаимодействие сервисов |
| **Auth** | JWT | Аутентификация устройств |
| **Мониторинг** | Prometheus + Grafana | Метрики системы |
| **Контейнеризация** | Docker & Docker Compose | Оркестрация |

---

## 📁 Структура проекта

```
IoT-Platform/
├── cmd/                           # Исполняемые сервисы
│   ├── ingestion/main.go          # Сервис приёма данных
│   ├── processor/main.go           # Сервис обработки
│   └── sso/main.go                 # Сервис аутентификации
│
├── internal/                       # Внутренние пакеты
│   ├── api/
│   │   ├── middleware/auth.go      # Middleware аутентификации
│   │   └── sso/handlers.go         # HTTP-хендлеры SSO
│   │
│   ├── broker/
│   │   └── kafka/
│   │       ├── consumer.go         # Потребитель Kafka
│   │       └── producer.go         # Производитель Kafka
│   │
│   ├── config/
│   │   └── config.go               # Конфигурация приложения
│   │
│   ├── grpc/
│   │   └── auth/
│   │       └── server.go           # gRPC сервер аутентификации
│   │
│   ├── lib/
│   │   └── jwt/
│   │       └── jwt.go              # JWT токены
│   │
│   ├── model/
│   │   └── models.go               # Структуры данных
│   │
│   └── storage/
│       ├── storage.go              # Интерфейсы хранилища
│       ├── device_repository.go    # Репозиторий устройств
│       ├── user_repository.go      # Репозиторий пользователей
│       ├── clickhouse/
│       │   └── clickhouse.go        # Драйвер ClickHouse
│       └── redis/
│           └── redis.go            # Драйвер Redis
│
├── protos/                         # Protocol Buffers
│   ├── sso.proto                   # Определение gRPC API
│   └── gen/                        # Сгенерированные файлы
│
├── migrations/
│   └── 001_init.sql                # SQL миграции БД
│
├── docker-compose.yml              # Контейнеризация
├── go.mod                          # Go модули
└── README.md                       # Этот файл
```

---

## 🚀 Быстрый старт

### Предварительные требования
- Docker & Docker Compose
- Go 1.25.0+ (для локальной разработки)
- Make (опционально)

### Установка и запуск

#### 1️⃣ Клонирование репозитория
```bash
git clone https://github.com/your-repo/iot-platform.git
cd iot-platform
```

#### 2️⃣ Запуск инфраструктуры
```bash
docker-compose up -d
```

Это поднимет:
- PostgreSQL (порт 5436)
- Kafka (порт 29092)
- Zookeeper (порт 2181)
- Redis (порт 6379)
- ClickHouse (HTTP: 8123, Native: 9000)
- Grafana (порт 3000)

#### 3️⃣ Применение миграций
```bash
docker-compose exec postgres psql -U app_user -d myapp_db -f /docker-entrypoint-initdb.d/001_init.sql
```

#### 4️⃣ Запуск сервисов (локально или в контейнере)

**Локально:**
```bash
# Терминал 1 - Ingestion Service
cd cmd/ingestion && go run main.go

# Терминал 2 - Processor Service
cd cmd/processor && go run main.go

# Терминал 3 - SSO Service
cd cmd/sso && go run main.go
```

**Или через Docker:**
```bash
docker-compose build
docker-compose up
```

#### 5️⃣ Проверка статуса
```bash
# Проверка Kafka
docker-compose exec kafka kafka-topics --list --bootstrap-server localhost:9092

# Проверка Redis
docker-compose exec redis redis-cli ping

# Проверка ClickHouse
curl http://localhost:8123/ping

# Доступ к Grafana
# http://localhost:3000 (admin/admin)
```

---

## 🎯 Сервисы

### 1. **SSO Service** (Аутентификация)
**Папка:** `cmd/sso/`

**Функции:**
- 🔐 Регистрация и вход пользователей
- 🎫 Выдача JWT токенов
- 🔑 Управление API ключами устройств
- ✅ Валидация токенов (gRPC)

**gRPC endpoints:**
```protobuf
service AuthService {
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
  rpc GetUserByID(GetUserByIDRequest) returns (GetUserByIDResponse);
}
```

**HTTP endpoints:**
- `POST /register` — регистрация пользователя
- `POST /login` — вход в систему
- `POST /devices` — создание нового устройства
- `GET /devices` — список устройств пользователя

---

### 2. **Ingestion Service** (Приём данных)
**Папка:** `cmd/ingestion/`

**Функции:**
- 📡 Приём данных от IoT-устройств
- 🔍 Валидация токена (через gRPC к SSO)
- 📤 Отправка данных в Kafka
- 📊 Первичная обработка метрик

**API:**
```bash
POST /telemetry
Content-Type: application/json
Authorization: Bearer <DEVICE_TOKEN>

{
  "device_id": "550e8400-e29b-41d4-a716-446655440000",
  "timestamp": 1702900946,
  "data": {
    "temperature": 23.5,
    "humidity": 65.2,
    "latitude": 55.7558,
    "longitude": 37.6173
  }
}
```

---

### 3. **Processor Service** (Обработка)
**Папка:** `cmd/processor/`

**Функции:**
- 🔄 Потребление данных из Kafka
- 🧮 Агрегация и вычисления
- 💾 Сохранение в ClickHouse (история)
- 🔴 Кэширование в Redis (real-time)
- 🚨 Генерация алертов

**Логика:**
```
Kafka Topic (telemetry) 
    ↓ consume ↓
  Parse JSON
    ↓
  Validate data
    ↓
  Aggregate (max, min, avg)
    ↓
  ┌─────────────┬───────────────┐
  ▼             ▼               ▼
Redis (cache) ClickHouse    Alerts
(live data)   (history)     (thresholds)
```

---

## 🔌 API

### SSO / Auth API

#### Регистрация пользователя
```bash
curl -X POST http://localhost:8001/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePassword123"
  }'
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

#### Вход
```bash
curl -X POST http://localhost:8001/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePassword123"
  }'
```

#### Создание устройства
```bash
curl -X POST http://localhost:8001/devices \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -d '{
    "name": "Temperature Sensor #1",
    "type": "temperature_sensor"
  }'
```

**Response:**
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "name": "Temperature Sensor #1",
  "type": "temperature_sensor",
  "token": "device_token_abc123xyz...",
  "created_at": "2023-12-18T10:15:30Z"
}
```

### Ingestion API

#### Отправка телеметрии
```bash
curl -X POST http://localhost:8000/telemetry \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer device_token_abc123xyz..." \
  -d '{
    "device_id": "660e8400-e29b-41d4-a716-446655440001",
    "timestamp": 1702900946,
    "data": {
      "temperature": 23.5,
      "humidity": 65.2,
      "latitude": 55.7558,
      "longitude": 37.6173
    }
  }'
```

---

## 📊 Модели данных

### User (Пользователь)
```go
type User struct {
    ID           uuid.UUID `json:"id" db:"id"`
    Email        string    `json:"email" db:"email"`
    Name         string    `json:"name" db:"name"`
    HashPassword string    `json:"-" db:"hash_password"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
    UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}
```

### Device (Устройство)
```go
type Device struct {
    ID        uuid.UUID `json:"id" db:"id"`
    UserID    uuid.UUID `json:"user_id" db:"user_id"`
    Name      string    `json:"name" db:"name"`
    Type      string    `json:"type" db:"type"`
    Token     string    `json:"token" db:"token"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
```

### Telemetry Record (Запись телеметрии)
```go
type TelemetryRecord struct {
    DeviceID  uuid.UUID              `json:"device_id"`
    Timestamp int64                  `json:"timestamp"`
    Data      map[string]interface{} `json:"data"`
}
```

---

## 💾 Схема БД

### PostgreSQL (Метаданные)

```sql
-- Пользователи
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(100),
    hash_password TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Устройства
CREATE TABLE devices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(50) NOT NULL,
    token VARCHAR(64) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Индексы для быстрого поиска
CREATE INDEX idx_devices_user_id ON devices(user_id);
CREATE INDEX idx_devices_token ON devices(token);
CREATE INDEX idx_users_email ON users(email);
```

### ClickHouse (Аналитика)
```sql
-- Телеметрия в ClickHouse
CREATE TABLE telemetry (
    timestamp DateTime,
    device_id String,
    temperature Float32,
    humidity Float32,
    latitude Float32,
    longitude Float32
) ENGINE = MergeTree()
ORDER BY (device_id, timestamp);
```

---

## 🐳 Docker Compose услуги

| Сервис | Контейнер | Порт (внешний:внутренний) | Переменные |
|--------|-----------|--------------------------|-----------|
| **PostgreSQL** | postgres:15-alpine | 5436:5432 | DB=myapp_db, USER=app_user, PASS=password |
| **Zookeeper** | cp-zookeeper:7.4.0 | 2181:2181 | CLIENT_PORT=2181 |
| **Kafka** | cp-kafka:7.4.0 | 29092:9092 | ZOOKEEPER_CONNECT=zookeeper:2181 |
| **Redis** | redis:7-alpine | 6379:6379 | — |
| **ClickHouse** | clickhouse-server:23.8 | 8123:8123, 9000:9000 | — |
| **Grafana** | grafana:latest | 3000:3000 | ADMIN_PASS=admin |

---

## 📈 Мониторинг

### Grafana Dashboard
- **URL:** http://localhost:3000
- **Логин:** admin
- **Пароль:** admin

**Доступные метрики:**
- 📊 Количество поступивших событий
- ⏱️ Время обработки
- 🛢️ Размер Kafka очереди
- 💾 Использование памяти (Redis)
- 🔴 Ошибки и исключения

### Prometheus метрики
- **Ingestion Service:** http://localhost:8000/metrics
- **Processor Service:** http://localhost:8002/metrics
- **SSO Service:** http://localhost:8001/metrics

---

## 🔐 Безопасность

### Аутентификация
- JWT токены для пользователей (долгоживущие)
- Device tokens для IoT устройств (специальные)
- gRPC валидация между сервисами

### Шифрование
- Пароли: bcrypt хеширование
- Передача данных: HTTPS/TLS в production
- JWT подпись: HS256

### Rate Limiting
- Ограничение по IP адресу
- Ограничение по токену устройства
- Защита от DDoS

---

## 📝 Логирование

Логи всех сервисов направлены в:
- `stdout` для Docker контейнеров
- Файлы логов в `./logs/` (при локальном запуске)

**Уровни логирования:**
```
DEBUG   - Детальная информация для разработки
INFO    - Основные события системы
WARN    - Предупреждения о потенциальных проблемах
ERROR   - Ошибки в работе
FATAL   - Критические ошибки (остановка сервиса)
```

---

## 🛠️ Разработка и отладка

### Запуск тестов
```bash
go test ./internal/...
```

### Генерация gRPC кода
```bash
# Требует protoc установленный
protoc --go_out=. --go-grpc_out=. protos/sso.proto
```

### Проверка форматирования кода
```bash
go fmt ./...
go vet ./...
```

### Локальная разработка с hot-reload
```bash
# Требует air установленный
air
```

---

## 📚 Документация компонентов

### [Сервис SSO](./internal/api/sso/handlers.go)
Управление аутентификацией и авторизацией пользователей.

### [Сервис Ingestion](./cmd/ingestion/main.go)
Высоконагруженный API для приёма телеметрических данных от миллионов устройств.

### [Сервис Processor](./cmd/processor/main.go)
Real-time обработка потока данных через Kafka.

### [JWT утилиты](./internal/lib/jwt/jwt.go)
Генерация и валидация токенов.

### [Хранилище](./internal/storage/)
Абстракции и реализации для работы с базами данных.

---

## 🚨 Troubleshooting

### Контейнеры не стартуют
```bash
# Очистка volume'ов
docker-compose down -v

# Пересборка контейнеров
docker-compose build --no-cache

# Запуск с логами
docker-compose up --follow
```

### Ошибка подключения к PostgreSQL
```bash
# Проверка, запущена ли БД
docker-compose ps postgres

# Просмотр логов
docker-compose logs postgres

# Пересоздание сервиса
docker-compose down postgres
docker-compose up -d postgres
```

### Kafka не потребляет сообщения
```bash
# Проверка топиков
docker-compose exec kafka kafka-topics --describe --topic telemetry --bootstrap-server localhost:9092

# Проверка консьюмеров
docker-compose exec kafka kafka-consumer-groups --list --bootstrap-server localhost:9092
```

