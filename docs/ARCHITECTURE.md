# Go Project Management — Codebase Documentation

A RESTful project and task management API built in Go using Gin, PostgreSQL (`pgx/v5`), JWT authentication, and Docker Compose.

## Feature Docs

- [Users & Auth](./users.md) — Registration, login, JWT middleware, profile & deletion
- [Projects](./projects.md) — Ownership-scoped project CRUD & status transitions
- [Tasks](./tasks.md) — Project-nested task CRUD with creator & nullable assignee details

---

## Architecture Overview

```mermaid
flowchart LR
    Client["HTTP Client"] --> Router["Gin Router (server.go)"]
    Router --> AuthMW["AuthRequired (JWT)"]
    Router --> UserC["UserController"]
    AuthMW --> UserC
    AuthMW --> ProjC["ProjectController"]
    AuthMW --> TaskC["TaskController"]
    UserC --> UserS["UserService"]
    ProjC --> ProjS["ProjectService"]
    TaskC --> TaskS["TaskService"]
    UserS --> UserR["PostgresRepository"]
    ProjS --> ProjR["ProjectRepository"]
    TaskS --> TaskR["TaskRepository"]
    UserR --> PG[("PostgreSQL 17 (pgxpool)")]
    ProjR --> PG
    TaskR --> PG
```

---

## Infrastructure & Configuration

| File | Purpose |
| :--- | :--- |
| `compose.yml` | Runs `postgres:17-alpine` (`go_pm_postgres`, healthcheck + `pgdata` volume) and `redis:7-alpine` (`go_pm_redis`, `redisdata` volume). |
| `internal/config/config.go` | Loads `.env` via `godotenv`; validates `PORT` (default `8080`), `JWT_SECRET`, and `DATABASE_URL`. |
| `internal/platform/database/postgres.go` | `NewPostgresPool` configures `pgxpool` (`MaxConns=10`, `MinConns=2`, `MaxConnLifetime=1h`) and runs `pool.Ping(ctx)` on startup. |
| `cmd/api/main.go` | Boots config, DB pool, repositories, and router; configures `http.Server` timeouts and `SIGINT`/`SIGTERM` graceful shutdown. |
| `internal/shared/errs/errors.go` | Shared sentinel errors across domains. |
| `internal/shared/id.go` | `GenerateNewUID()` 128-bit hex ID generator. |

---

## Database Schema (`migrations/`)

```mermaid
erDiagram
    users ||--o{ projects : "creates (created_by)"
    users ||--o{ tasks : "creates (created_by)"
    users ||--o{ tasks : "assigned (assigned_to)"
    projects ||--o{ tasks : "contains (project_id)"

    users {
        uuid id PK
        text email UK
        text name
        text hashed_password
        timestamptz created_at
        timestamptz updated_at
    }
    projects {
        uuid id PK
        varchar title
        text description
        varchar status
        uuid created_by FK
        timestamptz created_at
        timestamptz updated_at
    }
    tasks {
        uuid id PK
        varchar title
        text description
        varchar status
        varchar priority
        timestamptz due_date
        uuid project_id FK
        uuid assigned_to FK
        uuid created_by FK
        timestamptz created_at
        timestamptz updated_at
    }
```

---

## Quick Start

```bash
# 1. Start PostgreSQL & Redis
docker compose up -d

# 2. Apply SQL migrations
docker exec -i go_pm_postgres psql -U postgres -d project_management < migrations/000001_create_users_table.up.sql
docker exec -i go_pm_postgres psql -U postgres -d project_management < migrations/000002_create_projects_table.up.sql
docker exec -i go_pm_postgres psql -U postgres -d project_management < migrations/000003_create_tasks_table.up.sql

# 3. Run the API
go run ./cmd/api

# 4. Verify health
curl -i http://localhost:8080/health
```

---

## Current Build & Known Gaps
- `go build ./... && go test ./internal/...` passes (`internal/auth` and `internal/user/repository` have passing tests; `internal/project/*`, `internal/task/*`, and `internal/user/service` have no test files yet).
- `tests/health_test.go` and `tests/user_test.go` still need updating to match the current `httpserver.NewRouter(userRepo, projectRepo, taskRepo, pool, jwtSecret)` signature.
- `AssignTask`, `UnAssignTask`, and `ChangeStatus` are declared on `internal/task/interfaces/task.go` (`TaskRepository`) but not yet implemented on `TaskRepository`.
- Redis is configured in `compose.yml` but not yet wired into the Go application.
