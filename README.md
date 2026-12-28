# Shortener

## Запуск
    docker compose up --build

## Проверка
    curl -i -X POST localhost:8080/api/links -d '{"url":"https://go.dev","alias":"godev"}'
    curl -i localhost:8080/godev

## Тесты
    go mod tidy && go test ./...
