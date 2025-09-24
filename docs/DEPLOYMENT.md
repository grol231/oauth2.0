# Руководство по развертыванию OAuth 2.0 сервиса

## Содержание

1. [Требования](#требования)
2. [Локальное развертывание](#локальное-развертывание)
3. [Docker развертывание](#docker-развертывание)
4. [Production развертывание](#production-развертывание)
5. [Мониторинг и логирование](#мониторинг-и-логирование)
6. [Безопасность](#безопасность)
7. [Резервное копирование](#резервное-копирование)
8. [Troubleshooting](#troubleshooting)

## Требования

### Минимальные требования

- **CPU:** 1 vCPU
- **RAM:** 512 MB
- **Диск:** 1 GB свободного места
- **Сеть:** Доступ к интернету для загрузки зависимостей

### Рекомендуемые требования

- **CPU:** 2 vCPU
- **RAM:** 2 GB
- **Диск:** 10 GB SSD
- **Сеть:** Стабильное подключение

### Программное обеспечение

- **Go:** 1.21+
- **PostgreSQL:** 12+
- **Docker:** 20.10+ (для контейнерного развертывания)
- **Docker Compose:** 2.0+ (для контейнерного развертывания)

## Локальное развертывание

### 1. Подготовка окружения

```bash
# Клонирование репозитория
git clone <repository-url>
cd oauth2-service

# Установка зависимостей
make deps

# Установка инструментов разработки
make install-tools
```

### 2. Настройка базы данных

#### Вариант A: Docker PostgreSQL

```bash
# Запуск PostgreSQL в Docker
docker run -d --name postgres \
  -e POSTGRES_DB=oauth2 \
  -e POSTGRES_USER=oauth2 \
  -e POSTGRES_PASSWORD=password \
  -p 5432:5432 \
  postgres:15-alpine

# Проверка подключения
docker exec -it postgres psql -U oauth2 -d oauth2 -c "SELECT version();"
```

#### Вариант B: Локальная установка PostgreSQL

```bash
# Ubuntu/Debian
sudo apt update
sudo apt install postgresql postgresql-contrib

# Создание базы данных
sudo -u postgres createdb oauth2
sudo -u postgres createuser oauth2
sudo -u postgres psql -c "ALTER USER oauth2 PASSWORD 'password';"
sudo -u postgres psql -c "GRANT ALL PRIVILEGES ON DATABASE oauth2 TO oauth2;"
```

### 3. Настройка переменных окружения

```bash
# Копирование примера конфигурации
cp .env.example .env

# Редактирование конфигурации
nano .env
```

**Пример .env файла:**
```env
PORT=8080
DATABASE_URL=postgres://oauth2:password@localhost:5432/oauth2?sslmode=disable
JWT_SECRET=your-super-secret-jwt-key-change-in-production
ENVIRONMENT=development
```

### 4. Запуск приложения

```bash
# Запуск в режиме разработки
make run

# Или с hot reload
make dev
```

### 5. Проверка работоспособности

```bash
# Проверка health endpoint
curl http://localhost:8080/health

# Ожидаемый ответ
{"status":"ok"}
```

## Docker развертывание

### 1. Простое развертывание

```bash
# Запуск всех сервисов
make docker-compose-up

# Проверка статуса
docker-compose ps

# Просмотр логов
make docker-compose-logs
```

### 2. Настройка для продакшена

Создайте файл `docker-compose.prod.yml`:

```yaml
version: '3.8'

services:
  oauth2-service:
    environment:
      - ENVIRONMENT=production
      - JWT_SECRET=${JWT_SECRET}
      - DATABASE_URL=${DATABASE_URL}
    restart: unless-stopped
    deploy:
      resources:
        limits:
          memory: 1G
          cpus: '0.5'
        reservations:
          memory: 512M
          cpus: '0.25'

  postgres:
    environment:
      - POSTGRES_PASSWORD=${DB_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./backups:/backups
    restart: unless-stopped

  nginx:
    volumes:
      - ./nginx/ssl:/etc/nginx/ssl:ro
    restart: unless-stopped
```

### 3. SSL сертификаты

```bash
# Создание директории для SSL
mkdir -p nginx/ssl

# Генерация самоподписанного сертификата (для тестирования)
openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
  -keyout nginx/ssl/key.pem \
  -out nginx/ssl/cert.pem

# Для продакшена используйте Let's Encrypt или коммерческий сертификат
```

## Production развертывание

### 1. Подготовка сервера

```bash
# Обновление системы
sudo apt update && sudo apt upgrade -y

# Установка Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker $USER

# Установка Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose
```

### 2. Настройка базы данных

```bash
# Создание пользователя для приложения
sudo -u postgres createuser oauth2_prod
sudo -u postgres createdb oauth2_prod
sudo -u postgres psql -c "ALTER USER oauth2_prod PASSWORD 'strong_password_here';"
sudo -u postgres psql -c "GRANT ALL PRIVILEGES ON DATABASE oauth2_prod TO oauth2_prod;"
```

### 3. Настройка переменных окружения

```bash
# Создание .env файла для продакшена
cat > .env << EOF
PORT=8080
DATABASE_URL=postgres://oauth2_prod:strong_password_here@localhost:5432/oauth2_prod?sslmode=require
JWT_SECRET=$(openssl rand -base64 32)
ENVIRONMENT=production
EOF
```

### 4. Запуск в продакшене

```bash
# Запуск с продакшен конфигурацией
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d

# Проверка статуса
docker-compose ps
```

### 5. Настройка systemd (опционально)

Создайте файл `/etc/systemd/system/oauth2.service`:

```ini
[Unit]
Description=OAuth 2.0 Service
After=docker.service
Requires=docker.service

[Service]
Type=oneshot
RemainAfterExit=yes
WorkingDirectory=/path/to/oauth2-service
ExecStart=/usr/local/bin/docker-compose up -d
ExecStop=/usr/local/bin/docker-compose down
TimeoutStartSec=0

[Install]
WantedBy=multi-user.target
```

```bash
# Активация сервиса
sudo systemctl enable oauth2.service
sudo systemctl start oauth2.service
```

## Мониторинг и логирование

### 1. Логирование

```bash
# Просмотр логов приложения
docker-compose logs -f oauth2-service

# Просмотр логов базы данных
docker-compose logs -f postgres

# Просмотр всех логов
docker-compose logs -f
```

### 2. Мониторинг ресурсов

```bash
# Использование ресурсов контейнерами
docker stats

# Использование диска
df -h

# Использование памяти
free -h
```

### 3. Health checks

```bash
# Проверка здоровья сервиса
curl -f http://localhost:8080/health

# Проверка подключения к базе данных
docker-compose exec postgres pg_isready -U oauth2
```

### 4. Настройка мониторинга

Создайте файл `monitoring/prometheus.yml`:

```yaml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'oauth2-service'
    static_configs:
      - targets: ['oauth2-service:8080']
    metrics_path: '/metrics'
    scrape_interval: 5s
```

## Безопасность

### 1. Настройка файрвола

```bash
# Установка UFW
sudo apt install ufw

# Настройка правил
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow ssh
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw enable
```

### 2. SSL/TLS настройки

```bash
# Генерация сильного JWT секрета
openssl rand -base64 64

# Настройка SSL в nginx
# См. nginx/nginx.conf для деталей
```

### 3. Ограничение доступа к базе данных

```bash
# Настройка pg_hba.conf
echo "host oauth2_prod oauth2_prod 127.0.0.1/32 md5" | sudo tee -a /etc/postgresql/*/main/pg_hba.conf
sudo systemctl restart postgresql
```

### 4. Регулярные обновления

```bash
# Создание скрипта обновления
cat > update.sh << 'EOF'
#!/bin/bash
docker-compose pull
docker-compose up -d
docker system prune -f
EOF

chmod +x update.sh
```

## Резервное копирование

### 1. Резервное копирование базы данных

```bash
# Создание скрипта резервного копирования
cat > backup.sh << 'EOF'
#!/bin/bash
BACKUP_DIR="/backups"
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="oauth2_backup_$DATE.sql"

docker-compose exec -T postgres pg_dump -U oauth2 oauth2 > "$BACKUP_DIR/$BACKUP_FILE"
gzip "$BACKUP_DIR/$BACKUP_FILE"

# Удаление старых бэкапов (старше 30 дней)
find $BACKUP_DIR -name "oauth2_backup_*.sql.gz" -mtime +30 -delete
EOF

chmod +x backup.sh
```

### 2. Автоматическое резервное копирование

```bash
# Добавление в crontab
(crontab -l 2>/dev/null; echo "0 2 * * * /path/to/backup.sh") | crontab -
```

### 3. Восстановление из резервной копии

```bash
# Восстановление базы данных
gunzip -c /backups/oauth2_backup_20230101_020000.sql.gz | docker-compose exec -T postgres psql -U oauth2 oauth2
```

## Troubleshooting

### 1. Проблемы с подключением к базе данных

```bash
# Проверка статуса PostgreSQL
docker-compose exec postgres pg_isready -U oauth2

# Проверка логов базы данных
docker-compose logs postgres

# Проверка переменных окружения
docker-compose exec oauth2-service env | grep DATABASE
```

### 2. Проблемы с токенами

```bash
# Проверка JWT секрета
echo $JWT_SECRET

# Проверка валидности токена
curl -H "Authorization: Bearer YOUR_TOKEN" http://localhost:8080/api/v1/userinfo
```

### 3. Проблемы с производительностью

```bash
# Мониторинг ресурсов
docker stats

# Проверка логов на ошибки
docker-compose logs oauth2-service | grep ERROR

# Проверка подключений к базе данных
docker-compose exec postgres psql -U oauth2 -d oauth2 -c "SELECT count(*) FROM pg_stat_activity;"
```

### 4. Частые ошибки

**Ошибка:** `database connection failed`
**Решение:** Проверьте DATABASE_URL и убедитесь, что PostgreSQL запущен

**Ошибка:** `invalid token`
**Решение:** Проверьте JWT_SECRET и убедитесь, что токен не истек

**Ошибка:** `rate limit exceeded`
**Решение:** Увеличьте лимиты в nginx конфигурации или подождите

### 5. Полезные команды

```bash
# Перезапуск сервиса
docker-compose restart oauth2-service

# Просмотр конфигурации
docker-compose config

# Очистка неиспользуемых ресурсов
docker system prune -a

# Проверка здоровья всех сервисов
docker-compose ps
```

## Масштабирование

### 1. Горизонтальное масштабирование

```yaml
# docker-compose.scale.yml
version: '3.8'

services:
  oauth2-service:
    deploy:
      replicas: 3
    environment:
      - DATABASE_URL=postgres://oauth2:password@postgres:5432/oauth2?sslmode=disable
```

### 2. Load Balancer

```nginx
# nginx/load-balancer.conf
upstream oauth2_backend {
    server oauth2-service_1:8080;
    server oauth2-service_2:8080;
    server oauth2-service_3:8080;
}
```

### 3. Кеширование

```yaml
# Добавление Redis для кеширования
services:
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
```

Это руководство покрывает основные аспекты развертывания OAuth 2.0 сервиса. Для специфических требований вашей инфраструктуры может потребоваться дополнительная настройка.