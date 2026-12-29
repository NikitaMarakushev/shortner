# Shortener

URL shortener with click analytics.

**Stack:** Go, PostgreSQL, Redis, Kafka, ClickHouse, Prometheus, Docker Compose

## API

| Method | Path | Auth |
|---|---|---|
| POST | `/api/register` | |
| POST | `/api/login` | |
| POST | `/api/links` | JWT |
| GET | `/{code}` | |
| GET | `/api/links/{code}/stats` | JWT |
| DELETE | `/api/links/{code}` | JWT |

## Run
    docker compose up --build -d

## Check
    curl -i -X POST localhost:8080/api/links -d '{"url":"https://go.dev","alias":"godev"}'
    curl -i localhost:8080/godev

## Tests
    go mod tidy && go test ./...

## Load test:
    docker run --rm -i --add-host=host.docker.internal:host-gateway \
  -e BASE_URL=http://host.docker.internal:8080 grafana/k6 run - < load/redirect.js

## Routes query:
    histogram_quantile(0.99, sum by (le, route) (rate(http_request_duration_seconds_bucket[1m])))