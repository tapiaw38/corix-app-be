# coren-app-be

Go REST API (hexagonal architecture) that manages user profiles, credits, free trial, and license verification for the Corix ecosystem.

## Port: 8084

## Architecture

Same hexagonal pattern as auth-api-be:
```
cmd/api/           → main + config bootstrap
internal/
  domain/          → UserProfile, CreditTransaction
  adapters/
    datasources/repositories/  → user_profile, credit (PostgreSQL)
    http/payment/              → HTTP client for payment-api-be
    web/handlers/              → admin/, user/
    web/middlewares/           → JWT authorization, require_admin
  platform/
    appcontext/    → Factory pattern DI
    auth/          → JWT validation (shared secret with auth-api-be)
    config/        → ConfigurationService
    database/      → SQL client + migrations
    errors/        → ApplicationError + mappings
  usecases/
    user_profile/  → create_or_get, get, list, block, extend_free_trial
    credit/        → add, get_balance
    license/       → verify (free trial + payment-api-be + credits)
migrations/        → PostgreSQL schema
```

## Routes

### User (requires JWT)
- `GET /users/me/license` — license status (subscription + free trial + credits)
- `GET /users/me/credits` — credit balance + transactions

### Admin (requires JWT + ADMIN_USER_IDS env)
- `GET  /admin/users` — list users (?is_blocked=true, ?search=, ?limit=, ?offset=)
- `GET  /admin/users/:user_id`
- `PATCH /admin/users/:user_id/block` — `{"block": true, "reason": "..."}`
- `POST  /admin/users/:user_id/credits` — `{"amount": 100, "description": "..."}`
- `PATCH /admin/users/:user_id/free-trial` — `{"days": 30}`

## License Logic (verify usecase)
1. Check user is not blocked → 403 if blocked
2. Free trial active → is_active = true
3. Call payment-api-be GET /subscriptions/me → active/trialing → is_active = true
4. Credits > 0 → is_active = true

## Env vars
- JWT_SECRET — shared with auth-api-be and payment-api-be
- DATABASE_URL — own PostgreSQL
- PAYMENT_API_URL — http://localhost:8083
- AUTH_API_URL — http://localhost:8082
- ADMIN_USER_IDS — comma-separated user IDs with admin access

## Development
```bash
go run ./cmd/api/     # run
air                   # live reload
make migrate-up       # apply migrations
```
