# Сборка
FROM golang:alpine AS builder
WORKDIR /app
COPY . .
RUN go mod init go-optimizer || true
RUN go mod tidy || true
RUN CGO_ENABLED=0 GOOS=linux go build -o optimizer-service .

# Запуск в легком контейнере
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/optimizer-service .
EXPOSE 8080
CMD ["./optimizer-service"]