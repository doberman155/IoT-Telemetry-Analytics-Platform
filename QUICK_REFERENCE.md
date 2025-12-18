# ⚡ Быстрая справка - Команды для разработки

Все основные команды для работы с проектом в одном месте.

---

## 🚀 Запуск проекта

### Docker Compose (рекомендуется)
```bash
# Запустить всю инфраструктуру
docker-compose up -d

# Просмотр логов
docker-compose logs -f

# Остановить контейнеры
docker-compose down

# Очистить всё (включая данные)
docker-compose down -v
```

### Локальный запуск сервисов

```bash
# Терминал 1 - SSO Service
cd cmd/sso
go run main.go

# Терминал 2 - Ingestion Service
cd cmd/ingestion
go run main.go

# Терминал 3 - Processor Service
cd cmd/processor
go run main.go
```

---

## 🧪 Тестирование

```bash
# Все unit тесты
go test ./...

# С вербозностью
go test -v ./...

# Конкретный пакет
go test ./internal/lib/jwt/...

# Конкретный тест
go test -v -run TestGenerateToken ./internal/lib/jwt/...

# С покрытием
go test -coverprofile=coverage.out ./internal/...

# Просмотр coverage в браузере
go tool cover -html=coverage.out

# На race conditions
go test -race ./...
```

---

## 📊 Проверка кода

```bash
# Форматирование
go fmt ./...

# Проверка ошибок
go vet ./...

# Статический анализ (если установлен)
golangci-lint run ./...

# Сборка проекта
go build ./cmd/...

# Создать бинарник
go build -o sso cmd/sso/main.go
go build -o ingestion cmd/ingestion/main.go
go build -o processor cmd/processor/main.go
```

---

## 🔧 Управление зависимостями

```bash
# Загрузить зависимости
go get github.com/stretchr/testify

# Обновить все зависимости
go get -u ./...

# Очистить неиспользуемые
go mod tidy

# Проверить зависимости
go mod verify

# Скачать все зависимости
go mod download
```

---

## 🐳 Docker команды

```bash
# Собрать образ
docker-compose build

# Пересобрать без кэша
docker-compose build --no-cache

# Запустить контейнер с логами
docker-compose up

# В фоне
docker-compose up -d

# Посмотреть статус
docker-compose ps

# Посмотреть логи сервиса
docker-compose logs postgres
docker-compose logs kafka
docker-compose logs redis

# Войти в контейнер
docker-compose exec postgres bash
docker-compose exec redis redis-cli

# Остановить
docker-compose stop

# Перезагрузить
docker-compose restart

# Полная очистка
docker-compose down -v
```

---

## 💾 БД операции

```bash
# Войти в PostgreSQL
docker-compose exec postgres psql -U app_user -d myapp_db

# Применить миграции
docker-compose exec postgres psql -U app_user -d myapp_db -f /docker-entrypoint-initdb.d/001_init.sql

# Проверить таблицы
docker-compose exec postgres psql -U app_user -d myapp_db -c "\dt"

# Проверить ClickHouse
curl http://localhost:8123/ping

# Войти в Redis CLI
docker-compose exec redis redis-cli

# Список всех ключей Redis
docker-compose exec redis redis-cli KEYS "*"
```

---

## 🔗 Kafka операции

```bash
# Список топиков
docker-compose exec kafka kafka-topics --list --bootstrap-server localhost:9092

# Создать топик
docker-compose exec kafka kafka-topics --create --topic telemetry --bootstrap-server localhost:9092

# Описать топик
docker-compose exec kafka kafka-topics --describe --topic telemetry --bootstrap-server localhost:9092

# Отправить сообщение
docker-compose exec kafka kafka-console-producer --topic telemetry --bootstrap-server localhost:9092

# Потребить сообщения
docker-compose exec kafka kafka-console-consumer --topic telemetry --from-beginning --bootstrap-server localhost:9092

# Список консьюмер групп
docker-compose exec kafka kafka-consumer-groups --list --bootstrap-server localhost:9092
```

---

## 📡 API тесты

```bash
# Регистрация пользователя
curl -X POST http://localhost:8001/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "Test123!",
    "name": "Test User"
  }'

# Логин
curl -X POST http://localhost:8001/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "Test123!"
  }'

# Создание устройства (требует токен)
curl -X POST http://localhost:8001/devices \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{
    "name": "Sensor 1",
    "type": "temperature_sensor"
  }'

# Отправка телеметрии
curl -X POST http://localhost:8000/telemetry \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer DEVICE_TOKEN" \
  -d '{
    "token": "DEVICE_TOKEN",
    "data": {
      "temperature": 23.5,
      "humidity": 65.2
    }
  }'
```

---

## 🌐 Доступ к сервисам

| Сервис | URL | Назначение |
|--------|-----|-----------|
| **Grafana** | http://localhost:3000 | Графики и дашборды |
| **PostgreSQL** | localhost:5436 | БД (через psql) |
| **Redis** | localhost:6379 | Кэш (через redis-cli) |
| **ClickHouse** | http://localhost:8123 | Аналитика |
| **Kafka** | localhost:29092 | Очередь сообщений |
| **SSO API** | http://localhost:8001 | Аутентификация |
| **Ingestion API** | http://localhost:8000 | Приём данных |

---

## 🔍 Дебагинг

```bash
# Просмотр переменных окружения
go env

# Проверить версию Go
go version

# Проверить файл go.mod
cat go.mod

# Проверить что подключено
go list -m all

# Проверить где находится модуль
go list -m -json github.com/stretchr/testify

# Получить info о пакете
go info ./cmd/sso
```

---

## 🧹 Очистка и сброс

```bash
# Удалить бинарники
go clean

# Удалить кэш тестов
go clean -testcache

# Удалить все построенные файлы
go clean -r

# Очистить go.sum (пересчитает при необходимости)
go mod tidy

# Переиндексировать IDE (VS Code)
Ctrl+Shift+P → "Go: Reload Window"
```

---

## 📝 Логирование и отладка

```bash
# Включить debug логирование
export LOG_LEVEL=DEBUG

# Запустить с трассировкой (trace)
export GODEBUG=gctrace=1
go run cmd/sso/main.go

# Память, горутины
export GODEBUG=gctrace=1,allocfreetrace=1

# Отключить оптимизации компилятора (для отладки)
go run -gcflags="all=-N -l" cmd/sso/main.go

# Профилирование
go tool pprof http://localhost:6060/debug/pprof/profile
```

---

## 🚀 Production операции

```bash
# Собрать оптимизированный бинарник
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o sso cmd/sso/main.go

# Запустить с graceful shutdown
kill -SIGTERM $(pgrep -f 'sso|ingestion|processor')

# Проверить процесс
ps aux | grep 'sso\|ingestion\|processor'
```

---

## 📚 Документация

```bash
# Открыть локальную документацию Go
godoc -http=:6060
# Затем откройте http://localhost:6060

# Сгенерировать документацию проекта
go doc ./cmd/sso
go doc ./internal/storage

# Показать все функции в пакете
go doc internal/lib/jwt
```

---

## 🔐 Environment переменные

```bash
# Linux/Mac - создать .env файл
cat > .env << EOF
ENV=local
DATABASE_URL=postgres://app_user:password@localhost:5436/myapp_db
HTTP_SERVER_ADDRESS=localhost:8001
JWT_SECRET=your-super-secret-key-here
EOF

# Windows PowerShell
$env:ENV="local"
$env:DATABASE_URL="postgres://app_user:password@localhost:5436/myapp_db"
$env:HTTP_SERVER_ADDRESS="localhost:8001"
$env:JWT_SECRET="your-super-secret-key-here"
```
