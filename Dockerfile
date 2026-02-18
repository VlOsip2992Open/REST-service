#БЕРЁМ ГОТОВЫЙ ОБРАЗ С Go
FROM golang:1.26-alpine AS builder

#СОЗДАЁМ ПАПКУ ДЛЯ ПРОЕКТА
WORKDIR /app

#КОПИРУЕМ ФАЙЛЫ С ЗАВИСИМОСТЯМИ
COPY go.mod go.sum ./
RUN go mod download

#КОПИРУЕМ ВЕСЬ ПРОЕКТ И СОБИРАЕМ
COPY . .
RUN go build -o main ./cmd/main.go

#БЕРЁМ ЧИТСЫЙ ОБРАЗ ДЛЯ ЗАПУСКА
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

#КОПИРУЕМ СОБРАННУЮ ПРОГРАММУ
COPY --from=builder /app/main .
COPY --from=builder /app/.env .

#ЗАПУСКАЕМ
EXPOSE 8080
CMD ["./main"]