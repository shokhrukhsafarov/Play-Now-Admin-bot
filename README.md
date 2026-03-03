# Play Now — Admin Telegram Bot

Admin bot for **Play Now**, a football stadium booking platform. Stadium owners use this bot to register their facilities and manage incoming bookings.

## Features

- Register and manage football stadiums (photos, details, pricing)
- View active and historical orders (one-time, long-term, extra lessons)
- Accept or reject booking requests

## Tech Stack

- Go 1.20
- [go-telegram-bot-api](https://github.com/go-telegram-bot-api/telegram-bot-api)
- PostgreSQL (pgx)
- AWS S3 (minio-go)
- In-memory cache (go-cache)

## Environment Variables

All secrets must be provided via environment variables:

| Variable | Description |
|---|---|
| `BOT_TOKEN_PROD` | Admin bot token (production) |
| `BOT_TOKEN_TEST` | Admin bot token (test) |
| `CLIENT_BOT_TOKEN_PROD` | Client bot token (production) |
| `CLIENT_BOT_TOKEN_TEST` | Client bot token (test) |
| `POSTGRES_PROD_HOST` | Production DB host |
| `POSTGRES_PROD_USER` | Production DB user |
| `POSTGRES_PROD_PASSWORD` | Production DB password |
| `POSTGRES_PROD_DB_NAME` | Production DB name |
| `POSTGRES_TEST_HOST` | Test DB host |
| `POSTGRES_TEST_USER` | Test DB user |
| `POSTGRES_TEST_PASSWORD` | Test DB password |
| `POSTGRES_TEST_DB_NAME` | Test DB name |
| `S3_ENDPOINT` | S3 endpoint (e.g. `bucket.s3.eu-central-1.amazonaws.com`) |
| `S3_ACCESS_KEY` | AWS access key |
| `S3_SECRET_KEY` | AWS secret key |
| `S3_BUCKET` | S3 bucket name |

## Run

```bash
# Set env vars, then:
go run ./cmd/main.go
```

## Docker

```bash
docker build -t playnow-admin .
docker run --env-file .env playnow-admin
```
