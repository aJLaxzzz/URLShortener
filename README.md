# URL Shortener

Сервис для сокращения URL с поддержкой REST API и gRPC, валидацией URL, автоудалением неиспользуемых URL и хранением в PostgreSQL или in-memory.

## Запуск

1. Клонируйте репозиторий:
```bash
git clone https://github.com/aJLaxzzz/URLShortener.git
cd url
```

2. Выбор хранилища:
```bash
Перейдите в файл docker-compose.yml.
В строчке STORAGE: напишите "postgres" для postgreSQL.
Или напишите "inmemory" для in-memory хранилища.
```

3. Запустите приложение:
```bash
docker compose up --build -d
```

Приложение будет доступно по адресам:
- **REST API**: http://localhost:8080
- **gRPC API**: localhost:50051
- **PostgreSQL**: localhost:5432

## Тестирование

### Автоматические тесты

Запуск тестов (не запуская приложение):
```bash
go test -coverprofile=c.out ./...
```

### Тестирование в Postman

**1. Создание короткого URL (валидный)**

- **Метод:** `POST`
- **URL:** `http://localhost:8080/shorten`
- **Body (raw JSON):**
  ```json
  {
    "original_url": "https://example.com"
  }
  ```
- **Ожидаемый ответ:**
  ```json
  {
    "shortened_url": "CFA4arHRoD"
  }
  ```

**2. Получение оригинального URL**

- **Метод:** `GET`
- **URL:** `http://localhost:8080/{{shortened_url}}`
- **Ожидаемый ответ:**
  ```json
  {
    "original_url": "https://example.com"
  }
  ```

### Ручное тестирование

#### REST API

**Создание короткого URL:**
```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"original_url": "https://example.com"}'
```

Ответ:
```json
{"shortened_url":"CFA4arHRoD"}
```

**Получение оригинального URL:**
```bash
curl http://localhost:8080/CFA4arHRoD
```

Ответ:
```json
{"original_url":"https://example.com"}
```


#### gRPC API

**Создание короткого URL:**
```bash
grpcurl -plaintext \
  -import-path ./api/proto \
  -proto shortener.proto \
  -d '{"url": "https://github.com"}' \
  localhost:50051 \
  shortener.ShortenerService/Shorten
```

Ответ:
```json
{
  "shortenedUrl": "JMAEO51m0s"
}
```

**Получение оригинального URL:**
```bash
grpcurl -plaintext \
  -import-path ./api/proto \
  -proto shortener.proto \
  -d '{"shortened": "JMAEO51m0s"}' \
  localhost:50051 \
  shortener.ShortenerService/Resolve
```

Ответ:
```json
{
  "originalUrl": "https://github.com"
}
```

