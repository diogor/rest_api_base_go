# REST API Base Go

A REST API authentication service built with Go, Fiber, PostgreSQL, and sqlc.

## Features

- HTTP Framework (Fiber)
- Database (PostgreSQL with sqlc)
- Migrations (golang-migrate)
- Authentication (JWT)
- Password Hashing (bcrypt)

## Requirements

- Go 1.22+
- PostgreSQL
- Make (optional)
- [golang-migrate](https://github.com/golang-migrate/migrate)
- [sqlc](https://github.com/sqlc-dev/sqlc)
- [air](https://github.com/cosmtrek/air) (optional, for hot-reload)

## Setup

- Copy `.env.example` to `.env` and adjust as needed
- Install dependencies: `go mod download`

## Migrations

Apply migrations:

```bash
make migrate
```

Create new migration:

```bash
migrate create -ext sql -dir Internal/migrations -seq migration_name
```

## Development

Run with hot-reload:

```bash
make dev
```

Or build and run:

```bash
make build
./bin/api
```

## API Endpoints

| Method | Endpoint         | Description       |
| ------ | ---------------- | ----------------- |
| GET    | `/`              | Get current user  |
| POST   | `/auth/register` | Register new user |
| POST   | `/auth/token`    | Login             |
| POST   | `/auth/refresh`  | Refresh token     |

## Usage

Register a new user:

```bash
curl -X POST http://localhost:3000/auth/register \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+5511999999999", "password": "secret", "email": "user@example.com"}'
```

Login:

```bash
curl -X POST http://localhost:3000/auth/token \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "+5511999999999", "password": "secret"}'
```

Get current user:

```bash
curl -X GET http://localhost:3000/ \
  -H "Authorization: Bearer <access_token>"
```

Refresh token:

```bash
curl -X POST http://localhost:3000/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "<refresh_token>"}'
```
