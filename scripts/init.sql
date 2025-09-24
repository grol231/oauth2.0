-- Создание базы данных и пользователя (если не существуют)
-- Это выполняется автоматически через переменные окружения Docker

-- Создание расширений
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Создание индексов для оптимизации производительности
-- (GORM создаст таблицы автоматически, но мы можем добавить дополнительные индексы)

-- Индекс для быстрого поиска токенов по access_token
-- CREATE INDEX IF NOT EXISTS idx_tokens_access_token ON tokens(access_token);

-- Индекс для быстрого поиска токенов по refresh_token
-- CREATE INDEX IF NOT EXISTS idx_tokens_refresh_token ON tokens(refresh_token);

-- Индекс для быстрого поиска кодов авторизации по code
-- CREATE INDEX IF NOT EXISTS idx_auth_codes_code ON auth_codes(code);

-- Индекс для очистки истекших токенов
-- CREATE INDEX IF NOT EXISTS idx_tokens_expires_at ON tokens(expires_at);

-- Индекс для очистки истекших кодов авторизации
-- CREATE INDEX IF NOT EXISTS idx_auth_codes_expires_at ON auth_codes(expires_at);

-- Создание пользователя по умолчанию для тестирования
INSERT INTO users (id, username, email, password, first_name, last_name, is_active, created_at, updated_at)
VALUES (
    'demo-user-id',
    'demo',
    'demo@example.com',
    '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', -- password: "password"
    'Demo',
    'User',
    true,
    NOW(),
    NOW()
) ON CONFLICT (id) DO NOTHING;

-- Создание тестового клиента
INSERT INTO clients (id, name, secret, redirect_uris, grant_types, scopes, is_active, created_at, updated_at)
VALUES (
    'demo-client-id',
    'Demo Client',
    'demo-secret',
    ARRAY['https://example.com/callback', 'http://localhost:3000/callback'],
    ARRAY['authorization_code', 'refresh_token'],
    ARRAY['read', 'write', 'profile'],
    true,
    NOW(),
    NOW()
) ON CONFLICT (id) DO NOTHING;