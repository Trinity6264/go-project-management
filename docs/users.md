# Users & Auth Feature

Handles user registration, login (JWT issuance), profile lookup, and account deletion.

## Layers

| Layer | File | Responsibility |
| :--- | :--- | :--- |
| Controller | `internal/user/controller/user_controller.go` | HTTP binding, JWT `user_id` extraction, status mapping |
| Service | `internal/user/service/user.go` | Validation, bcrypt password hashing, JWT generation, email normalization |
| Interface | `internal/user/interface/user_interface.go` | `UserRepositoryInterface` contract |
| Repository (PG) | `internal/user/repository/postgres_repository.go` | `pgxpool` CRUD, `23505` → `ErrUserAlreadyExists`, `RowsAffected()` check |
| Repository (Mem) | `internal/user/repository/in_memory_repository.go` | Thread-safe in-memory store for unit tests |
| Model & DTOs | `internal/user/model/user.go`, `internal/user/dtos/user_dto.go` | `User`, `UserCreateRequest`, `UserLoginRequest`, `UserLoginResponse`, `UserResponse` |
| Auth | `internal/auth/jwt.go`, `internal/auth/middleware.go`, `internal/auth/password.go` | HS256 JWT (`24h` expiry), `AuthRequired(jwtSecret)` middleware, bcrypt helpers |

## Database Table (`migrations/000001_create_users_table.up.sql`)

- `id` (`UUID` PK, default `gen_random_uuid()`)
- `email` (`TEXT`, `NOT NULL`, `UNIQUE`)
- `name` (`TEXT`, `NOT NULL`)
- `hashed_password` (`TEXT`, `NOT NULL`)
- `created_at`, `updated_at` (`TIMESTAMPTZ`)

## Endpoints & Validation

- `POST /api/v1/users/register` *(Public)* — `email` (valid email), `password` (6–12 chars), `name` (3–20 chars) → `201 Created` with JWT
- `POST /api/v1/users/login` *(Public)* — `email`, `password` → `200 OK` with JWT
- `GET /api/v1/users/me` *(Bearer JWT)* → `200 OK` with `UserResponse`
- `DELETE /api/v1/users/me` *(Bearer JWT)* → `200 OK`

## `curl` Examples

```bash
# Register
curl -s -X POST http://localhost:8080/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{"email":"alex@example.com","password":"secret123","name":"Alex"}'

# Login (save the returned JWT into TOKEN)
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alex@example.com","password":"secret123"}' | jq -r '.token')

# Get current user profile
curl -s http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer $TOKEN"

# Delete current user
curl -s -X DELETE http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer $TOKEN"
```
