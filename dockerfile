FROM golang:1.24 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o url-shortener ./cmd/main.go

FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache curl postgresql-client bash \
    && curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.1/migrate.linux-amd64.tar.gz \
    | tar -xz -C /usr/local/bin \
    && chmod +x /usr/local/bin/migrate

COPY --from=builder /app/url-shortener .
COPY migrations ./migrations

EXPOSE 8080

CMD sh -c 'export DATABASE_URL="$DATABASE_URL"; \
export POSTGRES_CONN="$DATABASE_URL"; \
if [ "$STORAGE" = "postgres" ]; then \
  echo "Waiting for PostgreSQL..."; \
  until pg_isready -h db -U postgres -d url_db; do sleep 1; done; \
  echo "Running migrations..."; \
  psql "$DATABASE_URL" -f /app/migrations/init.sql; \
fi; \
echo "Starting Go app..."; \
./url-shortener'

