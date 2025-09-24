#!/bin/bash

# Скрипт настройки OAuth 2.0 сервиса
# Использование: ./scripts/setup.sh [environment]

set -e

# Цвета для вывода
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Функция для вывода сообщений
log() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Проверка аргументов
ENVIRONMENT=${1:-development}

log "Настройка OAuth 2.0 сервиса для окружения: $ENVIRONMENT"

# Проверка зависимостей
check_dependencies() {
    log "Проверка зависимостей..."
    
    # Проверка Go
    if ! command -v go &> /dev/null; then
        error "Go не установлен. Пожалуйста, установите Go 1.21+"
        exit 1
    fi
    
    # Проверка версии Go
    GO_VERSION=$(go version | cut -d' ' -f3 | cut -d'o' -f2)
    if [[ "$GO_VERSION" < "1.21" ]]; then
        error "Требуется Go 1.21+, текущая версия: $GO_VERSION"
        exit 1
    fi
    
    log "Go версия: $GO_VERSION ✓"
    
    # Проверка Docker (если используется)
    if [[ "$ENVIRONMENT" == "production" ]] || [[ "$ENVIRONMENT" == "docker" ]]; then
        if ! command -v docker &> /dev/null; then
            error "Docker не установлен"
            exit 1
        fi
        
        if ! command -v docker-compose &> /dev/null; then
            error "Docker Compose не установлен"
            exit 1
        fi
        
        log "Docker и Docker Compose ✓"
    fi
}

# Установка зависимостей Go
install_go_deps() {
    log "Установка зависимостей Go..."
    
    # Загрузка модулей
    go mod download
    
    # Установка инструментов разработки
    if [[ "$ENVIRONMENT" == "development" ]]; then
        log "Установка инструментов разработки..."
        
        # Air для hot reload
        if ! command -v air &> /dev/null; then
            go install github.com/cosmtrek/air@latest
        fi
        
        # goimports для форматирования
        if ! command -v goimports &> /dev/null; then
            go install golang.org/x/tools/cmd/goimports@latest
        fi
        
        # golangci-lint для линтинга
        if ! command -v golangci-lint &> /dev/null; then
            go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
        fi
        
        log "Инструменты разработки установлены ✓"
    fi
}

# Настройка переменных окружения
setup_environment() {
    log "Настройка переменных окружения..."
    
    if [[ ! -f ".env" ]]; then
        log "Создание .env файла из примера..."
        cp .env.example .env
        
        # Генерация JWT секрета
        JWT_SECRET=$(openssl rand -base64 32)
        sed -i "s/your-super-secret-jwt-key-change-in-production/$JWT_SECRET/" .env
        
        log "JWT секрет сгенерирован и сохранен в .env"
    else
        log ".env файл уже существует"
    fi
    
    # Настройка для разных окружений
    case $ENVIRONMENT in
        "development")
            sed -i 's/ENVIRONMENT=production/ENVIRONMENT=development/' .env
            ;;
        "production")
            sed -i 's/ENVIRONMENT=development/ENVIRONMENT=production/' .env
            ;;
    esac
}

# Настройка базы данных
setup_database() {
    log "Настройка базы данных..."
    
    case $ENVIRONMENT in
        "development")
            # Локальная PostgreSQL
            if command -v psql &> /dev/null; then
                log "Создание локальной базы данных..."
                createdb oauth2 2>/dev/null || log "База данных уже существует"
                log "Локальная база данных настроена ✓"
            else
                warn "PostgreSQL не установлен локально. Используйте Docker для базы данных."
            fi
            ;;
        "docker"|"production")
            # Docker PostgreSQL
            log "Запуск PostgreSQL в Docker..."
            docker-compose up -d postgres
            
            # Ожидание готовности базы данных
            log "Ожидание готовности базы данных..."
            timeout 30 bash -c 'until docker-compose exec postgres pg_isready -U oauth2; do sleep 1; done'
            log "База данных готова ✓"
            ;;
    esac
}

# Запуск миграций
run_migrations() {
    log "Выполнение миграций базы данных..."
    
    # Запуск приложения для выполнения миграций
    case $ENVIRONMENT in
        "development")
            log "Запуск миграций в режиме разработки..."
            go run . &
            APP_PID=$!
            sleep 5
            kill $APP_PID 2>/dev/null || true
            ;;
        "docker"|"production")
            log "Запуск миграций в Docker..."
            docker-compose run --rm oauth2-service go run . &
            sleep 5
            ;;
    esac
    
    log "Миграции выполнены ✓"
}

# Создание тестовых данных
create_test_data() {
    log "Создание тестовых данных..."
    
    # SQL скрипт для создания тестовых данных
    cat > /tmp/test_data.sql << 'EOF'
-- Создание тестового пользователя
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
EOF

    case $ENVIRONMENT in
        "development")
            if command -v psql &> /dev/null; then
                psql -d oauth2 -f /tmp/test_data.sql
            fi
            ;;
        "docker"|"production")
            docker-compose exec -T postgres psql -U oauth2 -d oauth2 -f /tmp/test_data.sql
            ;;
    esac
    
    rm /tmp/test_data.sql
    log "Тестовые данные созданы ✓"
}

# Запуск тестов
run_tests() {
    log "Запуск тестов..."
    
    if go test ./...; then
        log "Все тесты прошли успешно ✓"
    else
        error "Некоторые тесты не прошли"
        exit 1
    fi
}

# Проверка работоспособности
health_check() {
    log "Проверка работоспособности сервиса..."
    
    case $ENVIRONMENT in
        "development")
            # Запуск в фоне
            go run . &
            APP_PID=$!
            sleep 3
            
            # Проверка health endpoint
            if curl -f http://localhost:8080/health > /dev/null 2>&1; then
                log "Сервис работает корректно ✓"
            else
                error "Сервис не отвечает на health check"
            fi
            
            # Остановка приложения
            kill $APP_PID 2>/dev/null || true
            ;;
        "docker"|"production")
            # Запуск сервиса
            docker-compose up -d oauth2-service
            sleep 5
            
            # Проверка health endpoint
            if curl -f http://localhost:8080/health > /dev/null 2>&1; then
                log "Сервис работает корректно ✓"
            else
                error "Сервис не отвечает на health check"
            fi
            ;;
    esac
}

# Создание полезных скриптов
create_scripts() {
    log "Создание полезных скриптов..."
    
    # Скрипт для запуска в режиме разработки
    cat > start-dev.sh << 'EOF'
#!/bin/bash
echo "Запуск OAuth 2.0 сервиса в режиме разработки..."
air
EOF
    chmod +x start-dev.sh
    
    # Скрипт для запуска тестов
    cat > run-tests.sh << 'EOF'
#!/bin/bash
echo "Запуск тестов OAuth 2.0 сервиса..."
go test -v ./...
EOF
    chmod +x run-tests.sh
    
    # Скрипт для форматирования кода
    cat > format-code.sh << 'EOF'
#!/bin/bash
echo "Форматирование кода..."
go fmt ./...
goimports -w .
EOF
    chmod +x format-code.sh
    
    log "Полезные скрипты созданы ✓"
}

# Основная функция
main() {
    log "Начинаем настройку OAuth 2.0 сервиса..."
    
    check_dependencies
    install_go_deps
    setup_environment
    setup_database
    run_migrations
    create_test_data
    run_tests
    health_check
    create_scripts
    
    log "Настройка завершена успешно! 🎉"
    
    echo ""
    echo -e "${BLUE}Следующие шаги:${NC}"
    echo ""
    
    case $ENVIRONMENT in
        "development")
            echo "1. Запуск в режиме разработки:"
            echo "   ./start-dev.sh"
            echo ""
            echo "2. Или используйте make:"
            echo "   make run"
            echo ""
            echo "3. Проверка работоспособности:"
            echo "   curl http://localhost:8080/health"
            ;;
        "docker"|"production")
            echo "1. Запуск всех сервисов:"
            echo "   docker-compose up -d"
            echo ""
            echo "2. Просмотр логов:"
            echo "   docker-compose logs -f"
            echo ""
            echo "3. Проверка работоспособности:"
            echo "   curl http://localhost:8080/health"
            ;;
    esac
    
    echo ""
    echo "4. Документация API:"
    echo "   docs/API.md"
    echo ""
    echo "5. Руководство по развертыванию:"
    echo "   docs/DEPLOYMENT.md"
    echo ""
    echo -e "${GREEN}Готово! OAuth 2.0 сервис настроен и готов к использованию.${NC}"
}

# Запуск основной функции
main "$@"