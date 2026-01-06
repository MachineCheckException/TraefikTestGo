FROM golang:1.23-alpine AS builder

WORKDIR /app

# Копируем go.mod и go.sum для кэширования зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/users .

# Финальный образ
FROM alpine:latest

WORKDIR /root/

# Копируем скомпилированное приложение
COPY --from=builder /app/users .

# Создаём директорию для данных
RUN mkdir -p /root/data

EXPOSE 8080

CMD ["./users"]

