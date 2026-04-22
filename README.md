# coren-app-be

Go REST API for Coren account state, credits, free trial, device auth bootstrap, and license verification.

## Features

- User profile bootstrap for Coren sessions
- License verification for `coren-proxi`
- Credits and free-trial tracking
- Admin endpoints for user management
- Device authorization flow used by `corend auth login`

## Run

```bash
go run ./cmd/api
```

Default port: `8085`

## Environment

- `JWT_SECRET`
- `DATABASE_URL`
- `AUTH_API_URL`
- `ADMIN_USER_IDS`

## Key routes

- `POST /auth/device/request`
- `GET /auth/device/poll`
- `POST /auth/device/confirm`
- `POST /users/me/bootstrap`
- `GET /users/me/license`
- `GET /users/me/credits`

## Development

```bash
go build ./...
```
