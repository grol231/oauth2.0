# Makefile для OAuth 2.0 сервиса

.PHONY: help build run test clean docker-build docker-run docker-stop lint format

# Переменные
APP_NAME=oauth2-service
DOCKER_IMAGE=oauth2-service:latest
DOCKER_COMPOSE_FILE=docker-compose.yml

# Цвета для вывода
GREEN=\033[0;32m
YELLOW=\033[1;33m
RED=\033[0;31m
NC=\033[0m # No Color

help: ## Показать справку
	@echo "$(GREEN)Доступные команды:$(NC)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(YELLOW)%-15s$(NC) %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Собрать приложение
	@echo "$(GREEN)Сборка приложения...$(NC)"
	go build -o bin/$(APP_NAME) .

run: ## Запустить приложение
	@echo "$(GREEN)Запуск приложения...$(NC)"
	go run .

test: ## Запустить тесты
	@echo "$(GREEN)Запуск тестов...$(NC)"
	go test -v ./...

test-coverage: ## Запустить тесты с покрытием
	@echo "$(GREEN)Запуск тестов с покрытием...$(NC)"
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Отчет о покрытии сохранен в coverage.html$(NC)"

clean: ## Очистить артефакты сборки
	@echo "$(GREEN)Очистка...$(NC)"
	rm -rf bin/
	rm -f coverage.out coverage.html

lint: ## Запустить линтер
	@echo "$(GREEN)Запуск линтера...$(NC)"
	golangci-lint run

format: ## Форматировать код
	@echo "$(GREEN)Форматирование кода...$(NC)"
	go fmt ./...
	goimports -w .

deps: ## Установить зависимости
	@echo "$(GREEN)Установка зависимостей...$(NC)"
	go mod download
	go mod tidy

deps-update: ## Обновить зависимости
	@echo "$(GREEN)Обновление зависимостей...$(NC)"
	go get -u ./...
	go mod tidy

# Docker команды
docker-build: ## Собрать Docker образ
	@echo "$(GREEN)Сборка Docker образа...$(NC)"
	docker build -t $(DOCKER_IMAGE) .

docker-run: ## Запустить в Docker
	@echo "$(GREEN)Запуск в Docker...$(NC)"
	docker run -p 8080:8080 --env-file .env $(DOCKER_IMAGE)

docker-compose-up: ## Запустить с docker-compose
	@echo "$(GREEN)Запуск с docker-compose...$(NC)"
	docker-compose -f $(DOCKER_COMPOSE_FILE) up -d

docker-compose-down: ## Остановить docker-compose
	@echo "$(GREEN)Остановка docker-compose...$(NC)"
	docker-compose -f $(DOCKER_COMPOSE_FILE) down

docker-compose-logs: ## Показать логи docker-compose
	@echo "$(GREEN)Логи docker-compose...$(NC)"
	docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f

docker-compose-restart: ## Перезапустить docker-compose
	@echo "$(GREEN)Перезапуск docker-compose...$(NC)"
	docker-compose -f $(DOCKER_COMPOSE_FILE) restart

# База данных
db-migrate: ## Выполнить миграции
	@echo "$(GREEN)Выполнение миграций...$(NC)"
	# Добавьте команду для миграций, если используете migrate tool

db-seed: ## Заполнить базу тестовыми данными
	@echo "$(GREEN)Заполнение базы тестовыми данными...$(NC)"
	# Добавьте команду для заполнения базы

# Развертывание
deploy-dev: ## Развернуть в dev окружении
	@echo "$(GREEN)Развертывание в dev...$(NC)"
	docker-compose -f $(DOCKER_COMPOSE_FILE) -f docker-compose.dev.yml up -d

deploy-prod: ## Развернуть в prod окружении
	@echo "$(GREEN)Развертывание в prod...$(NC)"
	docker-compose -f $(DOCKER_COMPOSE_FILE) -f docker-compose.prod.yml up -d

# Мониторинг
health: ## Проверить здоровье сервиса
	@echo "$(GREEN)Проверка здоровья сервиса...$(NC)"
	curl -f http://localhost:8080/health || echo "$(RED)Сервис недоступен$(NC)"

logs: ## Показать логи приложения
	@echo "$(GREEN)Логи приложения...$(NC)"
	docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f oauth2-service

# Разработка
dev: ## Запустить в режиме разработки
	@echo "$(GREEN)Запуск в режиме разработки...$(NC)"
	air

install-tools: ## Установить инструменты разработки
	@echo "$(GREEN)Установка инструментов разработки...$(NC)"
	go install github.com/cosmtrek/air@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Полная настройка
setup: deps install-tools ## Полная настройка проекта
	@echo "$(GREEN)Настройка проекта завершена!$(NC)"

# Очистка Docker
docker-clean: ## Очистить Docker ресурсы
	@echo "$(GREEN)Очистка Docker ресурсов...$(NC)"
	docker system prune -f
	docker volume prune -f