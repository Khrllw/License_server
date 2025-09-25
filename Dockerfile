# Этап 1: Сборка
FROM golang:1.24-alpine AS builder

# Устанавливаем зависимости
RUN apk add --no-cache git make ca-certificates

WORKDIR /app

# Копируем go.mod и go.sum для кеширования зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь исходный код
COPY . .

# Собираем бинарник
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o LicenseService ./cmd/main.go

# Этап 2: Минимальный runtime
FROM alpine:latest

# Устанавливаем CA сертификаты для HTTPS
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Копируем бинарник из этапа сборки
COPY --from=builder /app/LicenseService .

# Копируем сертификаты для HTTPS (если есть)
# COPY ./certs /app/certs

# Экспортируем порт (тот, который слушает сервер, например 8443)
EXPOSE 8443

# Переменные окружения по умолчанию
ENV DATABASE_HOST=postgres \
    DATABASE_PORT=5432 \
    DATABASE_USER=license_user \
    DATABASE_PASSWORD=license_pass \
    DATABASE_NAME=license_db \
    LICENSE_HMAC_SECRET=supersecretkey \
    CERT_FILE=/app/certs/server.crt \
    KEY_FILE=/app/certs/server.key

# Команда запуска
CMD ["./LicenseService"]
