# OAuth 2.0 API Documentation

## Обзор

Данный API реализует OAuth 2.0 Authorization Server согласно RFC 6749. Сервер поддерживает Authorization Code Flow с возможностью обновления токенов.

## Базовый URL

```
http://localhost:8080/api/v1
```

## Аутентификация

API использует OAuth 2.0 Bearer токены для аутентификации защищенных endpoints.

```
Authorization: Bearer <access_token>
```

## OAuth 2.0 Endpoints

### 1. Authorization Endpoint

Инициирует процесс авторизации OAuth 2.0.

**Endpoint:** `GET /api/v1/authorize`

**Параметры запроса:**

| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| `client_id` | string | Да | Идентификатор клиента |
| `redirect_uri` | string | Да | URI для перенаправления после авторизации |
| `response_type` | string | Да | Тип ответа (должен быть "code") |
| `scope` | string | Нет | Области доступа (разделенные пробелами) |
| `state` | string | Нет | Состояние для защиты от CSRF |

**Пример запроса:**
```
GET /api/v1/authorize?client_id=demo-client-id&redirect_uri=https://example.com/callback&response_type=code&scope=read+write&state=xyz123
```

**Ответ:**
- **Успех:** HTTP 302 Redirect на `redirect_uri` с параметрами `code` и `state`
- **Ошибка:** HTTP 400 Bad Request с описанием ошибки

**Возможные ошибки:**
- `invalid_client` - Неверный client_id
- `invalid_request` - Неверный redirect_uri
- `unsupported_response_type` - Неподдерживаемый response_type
- `unauthorized_client` - Клиент не авторизован для данного grant_type
- `invalid_scope` - Неверная область доступа

### 2. Token Endpoint

Обменивает код авторизации на токен доступа.

**Endpoint:** `POST /api/v1/token`

**Content-Type:** `application/x-www-form-urlencoded`

#### Authorization Code Grant

**Параметры:**

| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| `grant_type` | string | Да | "authorization_code" |
| `code` | string | Да | Код авторизации |
| `redirect_uri` | string | Да | URI перенаправления |
| `client_id` | string | Да | Идентификатор клиента |
| `client_secret` | string | Да | Секрет клиента |

**Пример запроса:**
```bash
curl -X POST http://localhost:8080/api/v1/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=authorization_code&code=AUTH_CODE&redirect_uri=https://example.com/callback&client_id=demo-client-id&client_secret=demo-secret"
```

#### Refresh Token Grant

**Параметры:**

| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| `grant_type` | string | Да | "refresh_token" |
| `refresh_token` | string | Да | Refresh токен |
| `client_id` | string | Да | Идентификатор клиента |
| `client_secret` | string | Да | Секрет клиента |

**Пример запроса:**
```bash
curl -X POST http://localhost:8080/api/v1/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=refresh_token&refresh_token=REFRESH_TOKEN&client_id=demo-client-id&client_secret=demo-secret"
```

**Успешный ответ:**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_in": 3600,
  "refresh_token": "refresh_token_here",
  "scope": "read write"
}
```

**Возможные ошибки:**
- `invalid_request` - Неверный запрос
- `invalid_client` - Неверный клиент
- `invalid_grant` - Неверный код авторизации или refresh токен
- `unsupported_grant_type` - Неподдерживаемый grant_type
- `server_error` - Внутренняя ошибка сервера

### 3. Revoke Token Endpoint

Отзывает токен доступа.

**Endpoint:** `POST /api/v1/revoke`

**Параметры:**

| Параметр | Тип | Обязательный | Описание |
|----------|-----|--------------|----------|
| `token` | string | Да | Токен для отзыва |

**Пример запроса:**
```bash
curl -X POST http://localhost:8080/api/v1/revoke \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "token=ACCESS_TOKEN"
```

**Успешный ответ:**
```json
{
  "message": "Token revoked successfully"
}
```

### 4. User Info Endpoint

Возвращает информацию о пользователе по токену доступа.

**Endpoint:** `GET /api/v1/userinfo`

**Заголовки:**
- `Authorization: Bearer <access_token>`

**Пример запроса:**
```bash
curl -H "Authorization: Bearer ACCESS_TOKEN" \
  http://localhost:8080/api/v1/userinfo
```

**Успешный ответ:**
```json
{
  "id": "user-id",
  "username": "username",
  "email": "user@example.com",
  "name": "Full Name"
}
```

**Возможные ошибки:**
- `invalid_token` - Неверный или истекший токен

## Client Management Endpoints

### 1. Create Client

Создает нового OAuth клиента.

**Endpoint:** `POST /api/v1/clients`

**Content-Type:** `application/json`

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

**Успешный ответ:**
```json
{
  "id": "client-id",
  "name": "My Application",
  "redirect_uris": ["https://example.com/callback"],
  "grant_types": ["authorization_code", "refresh_token"],
  "scopes": ["read", "write", "profile"],
  "is_active": true,
  "created_at": "2023-01-01T00:00:00Z",
  "updated_at": "2023-01-01T00:00:00Z"
}
```

### 2. Get Client

Получает информацию о клиенте по ID.

**Endpoint:** `GET /api/v1/clients/{id}`

**Параметры пути:**
- `id` - Идентификатор клиента

**Пример запроса:**
```bash
curl http://localhost:8080/api/v1/clients/demo-client-id
```

**Успешный ответ:**
```json
{
  "id": "demo-client-id",
  "name": "Demo Client",
  "redirect_uris": ["https://example.com/callback"],
  "grant_types": ["authorization_code"],
  "scopes": ["read", "write"],
  "is_active": true,
  "created_at": "2023-01-01T00:00:00Z",
  "updated_at": "2023-01-01T00:00:00Z"
}
```

### 3. Update Client

Обновляет информацию о клиенте.

**Endpoint:** `PUT /api/v1/clients/{id}`

**Content-Type:** `application/json`

**Тело запроса:**
```json
{
  "name": "Updated Application Name",
  "redirect_uris": ["https://example.com/callback", "https://app.com/oauth"],
  "grant_types": ["authorization_code", "refresh_token"],
  "scopes": ["read", "write", "admin"],
  "is_active": true
}
```

**Успешный ответ:**
```json
{
  "id": "client-id",
  "name": "Updated Application Name",
  "redirect_uris": ["https://example.com/callback", "https://app.com/oauth"],
  "grant_types": ["authorization_code", "refresh_token"],
  "scopes": ["read", "write", "admin"],
  "is_active": true,
  "created_at": "2023-01-01T00:00:00Z",
  "updated_at": "2023-01-01T12:00:00Z"
}
```

### 4. Delete Client

Удаляет клиента.

**Endpoint:** `DELETE /api/v1/clients/{id}`

**Параметры пути:**
- `id` - Идентификатор клиента

**Пример запроса:**
```bash
curl -X DELETE http://localhost:8080/api/v1/clients/client-id
```

**Успешный ответ:**
```json
{
  "message": "Client deleted successfully"
}
```

## Health Check

### Health Endpoint

Проверяет состояние сервиса.

**Endpoint:** `GET /health`

**Пример запроса:**
```bash
curl http://localhost:8080/health
```

**Успешный ответ:**
```json
{
  "status": "ok"
}
```

## Коды ошибок

| Код | Описание |
|-----|----------|
| 200 | OK |
| 201 | Created |
| 302 | Found (Redirect) |
| 400 | Bad Request |
| 401 | Unauthorized |
| 403 | Forbidden |
| 404 | Not Found |
| 500 | Internal Server Error |

## OAuth 2.0 Error Codes

| Код ошибки | Описание |
|------------|----------|
| `invalid_request` | Запрос неверно сформирован |
| `invalid_client` | Неверный client_id или client_secret |
| `invalid_grant` | Неверный код авторизации или refresh токен |
| `unauthorized_client` | Клиент не авторизован для данного grant_type |
| `unsupported_grant_type` | Неподдерживаемый grant_type |
| `invalid_scope` | Неверная область доступа |
| `server_error` | Внутренняя ошибка сервера |
| `temporarily_unavailable` | Сервер временно недоступен |

## Rate Limiting

API имеет встроенное ограничение скорости запросов:

- **Authorization endpoint:** 5 запросов в секунду
- **Token endpoint:** 5 запросов в секунду  
- **Остальные endpoints:** 10 запросов в секунду

При превышении лимита возвращается HTTP 429 Too Many Requests.

## Примеры использования

### Полный OAuth 2.0 Flow

1. **Создание клиента:**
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

2. **Получение кода авторизации:**
Откройте в браузере:
```
http://localhost:8080/api/v1/authorize?client_id=YOUR_CLIENT_ID&redirect_uri=https://myapp.com/callback&response_type=code&scope=read+write
```

3. **Обмен кода на токен:**
```bash
curl -X POST http://localhost:8080/api/v1/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=authorization_code&code=AUTH_CODE&redirect_uri=https://myapp.com/callback&client_id=YOUR_CLIENT_ID&client_secret=YOUR_SECRET"
```

4. **Использование токена:**
```bash
curl -H "Authorization: Bearer ACCESS_TOKEN" \
  http://localhost:8080/api/v1/userinfo
```

5. **Обновление токена:**
```bash
curl -X POST http://localhost:8080/api/v1/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=refresh_token&refresh_token=REFRESH_TOKEN&client_id=YOUR_CLIENT_ID&client_secret=YOUR_SECRET"
```

6. **Отзыв токена:**
```bash
curl -X POST http://localhost:8080/api/v1/revoke \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "token=ACCESS_TOKEN"
```