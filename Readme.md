# Link Storage Service

[![Go Version](https://img.shields.io/badge/Go-1.26-blue.svg)](https://golang.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-blue.svg)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-7-red.svg)](https://redis.io/)
[![Docker](https://img.shields.io/badge/Docker-✓-blue.svg)](https://www.docker.com/)

Сервис для сокращения ссылок с возможностью отслеживания статистики переходов. 
Используется PostgreSQL для хранения данных и Redis для кеширования.

## Содержание

- [Возможности](#-возможности)
- [Технологии](#-технологии)
- [Архитектура](#-архитектура)
- [API Endpoints](#-api-endpoints)
- [Быстрый старт](#-быстрый-старт)
- [Конфигурация](#-конфигурация)
- [Разработка](#-разработка)
- [Тестирование](#-тестирование)
- [Структура проекта](#-структура-проекта)
- [Лицензия](#-лицензия)

##  Возможности

-  **Создание коротких ссылок** - генерация уникальных коротких кодов
-  **Статистика переходов** - автоматический подсчет количества посещений
-  **Кеширование** - ускорение доступа через Redis
-  **Пагинированный список** - удобный просмотр всех ссылок
-  **Управление** - удаление ссылок
-  **Контейнеризация** - запуск через Docker Compose

##  Технологии

- **Язык**: Go 1.26
- **База данных**: PostgreSQL 15
- **Кеш**: Redis 7
- **Контейнеризация**: Docker & Docker Compose

## API Endpoints

### 1. Создание короткой ссылки

```http
POST /links
Content-Type: application/json
```

**Request:**
```json
{
  "url": "https://example.com/some/very/long/url"
}
```

**Response:** `201 Created`
```json
{
  "short_code": "abc123"
}
```

### 2. Получение оригинальной ссылки

```http
GET /links/{short_code}
```

**Response:** `200 OK`
```json
{
  "url": "https://example.com/some/very/long/url",
  "visits": 15
}
```

**Примечание:** При каждом запросе счетчик `visits` автоматически увеличивается.

### 3. Получение списка ссылок

```http
GET /links?limit=10&offset=0
```

**Query параметры:**
- `limit` - количество записей (по умолчанию: 20, максимум: 100)
- `offset` - смещение для пагинации (по умолчанию: 0)

**Response:** `200 OK`
```json
{
  "data": [
    {
      "id": 1,
      "short_code": "abc123",
      "original_url": "https://example.com",
      "created_at": "2024-01-01T12:00:00Z",
      "visits": 15
    }
  ],
  "total": 100,
  "limit": 10,
  "offset": 0
}
```

### 4. Удаление ссылки

```http
DELETE /links/{short_code}
```

**Response:** `204 No Content`

### 5. Получение статистики

```http
GET /links/{short_code}/stats
```

**Response:** `200 OK`
```json
{
  "short_code": "abc123",
  "url": "https://example.com",
  "visits": 15,
  "created_at": "2024-01-01T12:00:00Z"
}
```

## Быстрый старт

### Требования

- Docker & Docker Compose
- Make (опционально, для удобства)
- Go 1.26+ (для локальной разработки)

### Запуск через Docker Compose

1. **Клонируйте репозиторий:**
```bash
git clone https://github.com/yourusername/link-storage.git
cd link-storage
```

2. **Создайте конфигурационный файл:**
```bash
cp .env.example .env
```

3. **Запустите сервис:**
```bash
# С Makefile
make up

# Без Makefile
docker-compose up -d
```

4. **Проверьте работу:**
```bash
curl http://localhost:8080/links?limit=1
```

## ⚙️ Конфигурация

Конфигурация осуществляется через переменные окружения в файле `.env`:

```env
# PostgreSQL
DB_HOST=postgres          # Хост БД
DB_PORT=5432              # Порт БД
DB_USER=postgres          # Пользователь
DB_PASSWORD=postgres      # Пароль
DB_NAME=linkdb            # Имя базы данных
DB_SSLMODE=disable        # SSL режим

# Redis
REDIS_HOST=redis          # Хост Redis
REDIS_PORT=6379           # Порт Redis
REDIS_PASSWORD=           # Пароль (опционально)
REDIS_DB=0                # Номер базы данных
REDIS_TTL=3600            # TTL в секундах (1 час)

# Сервер
SERVER_PORT=8080          # Порт сервера
```