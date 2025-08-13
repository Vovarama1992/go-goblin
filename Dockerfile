# 1. Build stage
FROM golang:1.23 AS builder

# Рабочая директория
WORKDIR /app

# Кэшируем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем код
COPY . .

# Сборка бинаря
RUN CGO_ENABLED=0 GOOS=linux go build -o goblin ./cmd

# 2. Runtime stage
FROM alpine:3.20

# Рабочая директория
WORKDIR /app

# Устанавливаем корневые сертификаты для HTTPS-запросов
RUN apk --no-cache add ca-certificates

# Копируем бинарь и миграции
COPY --from=builder /app/goblin .
COPY --from=builder /app/migrations ./migrations

EXPOSE 3001

# Запуск
CMD ["./goblin"]