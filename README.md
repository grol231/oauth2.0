# OAuth 2.0 Authorization Server

Полнофункциональный сервер авторизации OAuth 2.0, реализованный на Go с использованием Gin framework и PostgreSQL.

## 🚀 Возможности

- **OAuth 2.0 Authorization Code Flow** - Полная поддержка стандартного потока авторизации
- **JWT Access Tokens** - Безопасные токены доступа с настраиваемым временем жизни
- **Refresh Tokens** - Обновление токенов без повторной авторизации
- **Client Management** - Управление OAuth клиентами
- **Scope-based Authorization** - Авторизация на основе областей доступа
- **Database Integration** - Интеграция с PostgreSQL через GORM
- **Docker Support** - Готовые контейнеры для развертывания
- **Comprehensive Testing** - Полное покрытие тестами
- **Security Middleware** - CORS, rate limiting, JWT validation

## 📋 Требования

- Go 1.21+
- PostgreSQL 12+
- Docker & Docker Compose (для контейнерного развертывания)

## 🛠 Установка и запуск

### Локальная разработка

1. **Клонируйте репозиторий:**
```bash
git clone <repository-url>
cd oauth2-service
```

2. **Установите зависимости:**
```bash
make deps
```

3. **Настройте переменные окружения:**
```bash
cp .env.example .env
# Отредактируйте .env файл под ваши нужды
```

4. **Запустите PostgreSQL:**
```bash
docker run -d --name postgres \
  -e POSTGRES_DB=oauth2 \
  -e POSTGRES_USER=oauth2 \
  -e POSTGRES_PASSWORD=password \
  -p 5432:5432 \
  postgres:15-alpine
```

5. **Запустите приложение:**
```bash
make run
```

### Docker развертывание

1. **Запустите все сервисы:**
```bash
make docker-compose-up
```

2. **Проверьте статус:**
```bash
make health
```

## 📚 API Документация

### Базовый URL
```
http://localhost:8080/api/v1
```

### OAuth 2.0 Endpoints

#### 1. Authorization Endpoint
```
GET /api/v1/authorize
```

**Параметры:**
- `client_id` (required) - ID клиента
- `redirect_uri` (required) - URI для перенаправления
- `response_type` (required) - Тип ответа (должен быть "code")
- `scope` (optional) - Области доступа
- `state` (optional) - Состояние для защиты от CSRF

**Пример:**
```
GET /api/v1/authorize?client_id=demo-client-id&redirect_uri=https://example.com/callback&response_type=code&scope=read+write&state=xyz123
```

#### 2. Token Endpoint
```
POST /api/v1/token
```

**Параметры (Authorization Code Grant):**
- `grant_type` - "authorization_code"
- `code` - Код авторизации
- `redirect_uri` - URI перенаправления
- `client_id` - ID клиента
- `client_secret` - Секрет клиента

**Параметры (Refresh Token Grant):**
- `grant_type` - "refresh_token"
- `refresh_token` - Refresh токен
- `client_id` - ID клиента
- `client_secret` - Секрет клиента

**Ответ:**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_in": 3600,
  "refresh_token": "refresh_token_here",
  "scope": "read write"
}
```

#### 3. Revoke Token Endpoint
```
POST /api/v1/revoke
```

**Параметры:**
- `token` - Токен для отзыва

#### 4. User Info Endpoint
```
GET /api/v1/userinfo
```

**Заголовки:**
- `Authorization: Bearer <access_token>`

**Ответ:**
```json
{
  "id": "user-id",
  "username": "username",
  "email": "user@example.com",
  "name": "Full Name"
}
```

### Client Management Endpoints

#### 1. Create Client
```
POST /api/v1/clients
```

**Тело запроса:**
```json
{
  "name": "My Application",
  "secret": "client-secret",
  "redirect_uris": ["https://example.com/callback"],
  "grant_types": ["authorization_code", "refresh_token"],
  "scopes": ["read", "write", "profile"]
}
```

#### 2. Get Client
```
GET /api/v1/clients/{id}
```

#### 3. Update Client
```
PUT /api/v1/clients/{id}
```

#### 4. Delete Client
```
DELETE /api/v1/clients/{id}
```

## 🔧 Конфигурация

### Переменные окружения

| Переменная | Описание | По умолчанию |
|------------|----------|--------------|
| `PORT` | Порт сервера | 8080 |
| `DATABASE_URL` | URL базы данных | postgres://oauth2:password@localhost:5432/oauth2?sslmode=disable |
| `JWT_SECRET` | Секретный ключ для JWT | your-secret-key-change-in-production |
| `ENVIRONMENT` | Окружение | development |

### Настройка базы данных

Сервис автоматически создает необходимые таблицы при запуске. Для продакшена рекомендуется:

1. Создать отдельную базу данных
2. Настроить SSL соединение
3. Настроить резервное копирование

## 🧪 Тестирование

### Запуск тестов
```bash
make test
```

### Тесты с покрытием
```bash
make test-coverage
```

### Линтинг
```bash
make lint
```

## 🐳 Docker

### Сборка образа
```bash
make docker-build
```

### Запуск контейнера
```bash
make docker-run
```

### Docker Compose
```bash
# Запуск всех сервисов
make docker-compose-up

# Остановка
make docker-compose-down

# Логи
make docker-compose-logs
```

## 📊 Мониторинг

### Health Check
```bash
curl http://localhost:8080/health
```

### Логи
```bash
make logs
```

## 🔒 Безопасность

### Рекомендации для продакшена

1. **Измените JWT_SECRET** на криптографически стойкий ключ
2. **Используйте HTTPS** для всех endpoints
3. **Настройте rate limiting** для предотвращения атак
4. **Регулярно обновляйте зависимости**
5. **Настройте мониторинг** и логирование
6. **Используйте сильные пароли** для базы данных

### CORS настройки

По умолчанию CORS настроен для всех доменов. Для продакшена ограничьте разрешенные домены:

```go
c.Header("Access-Control-Allow-Origin", "https://yourdomain.com")
```

## 🚀 Развертывание

### Development
```bash
make deploy-dev
```

### Production
```bash
make deploy-prod
```

## 📝 Примеры использования

### 1. Создание клиента

```bash
curl -X POST http://localhost:8080/api/v1/clients \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My App",
    "secret": "my-secret",
    "redirect_uris": ["https://myapp.com/callback"],
    "grant_types": ["authorization_code"],
    "scopes": ["read", "write"]
  }'
```

### 2. Получение кода авторизации

Откройте в браузере:
```
http://localhost:8080/api/v1/authorize?client_id=YOUR_CLIENT_ID&redirect_uri=https://myapp.com/callback&response_type=code&scope=read+write
```

### 3. Обмен кода на токен

```bash
curl -X POST http://localhost:8080/api/v1/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=authorization_code&code=AUTH_CODE&redirect_uri=https://myapp.com/callback&client_id=YOUR_CLIENT_ID&client_secret=YOUR_SECRET"
```

### 4. Использование токена

```bash
curl -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  http://localhost:8080/api/v1/userinfo
```

## 🤝 Вклад в проект

1. Форкните репозиторий
2. Создайте ветку для новой функции
3. Внесите изменения
4. Добавьте тесты
5. Создайте Pull Request

## 📄 Лицензия

MIT License

## 🆘 Поддержка

Если у вас есть вопросы или проблемы:

1. Проверьте документацию
2. Посмотрите issues в репозитории
3. Создайте новый issue с подробным описанием проблемы

## 🔄 Changelog

### v1.0.0
- Первоначальный релиз
- OAuth 2.0 Authorization Code Flow
- JWT токены
- Client management
- Docker поддержка
- Полное покрытие тестами