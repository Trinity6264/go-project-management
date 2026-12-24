# Go Project Management API

A RESTful project management backend built with Go, Gin, PostgreSQL, and Docker.

## Tech Stack

- **Language:** Go (`1.27+`)
- **HTTP Framework:** [Gin](https://github.com/gin-gonic/gin) with `gin-helmet` security headers
- **Database:** PostgreSQL 17 (via Docker Compose) & [`pgx/v5`](https://github.com/jackc/pgx) (`pgxpool`)
- **Authentication:** JWT (`golang-jwt/jwt/v5`) & bcrypt password hashing (`golang.org/x/crypto`)
- **Configuration:** Environment variables via `godotenv`

## Project Structure

```text
.
├── cmd/api/                 # Application entry point (main.go)
├── internal/
│   ├── auth/                # JWT generation/middleware & password hashing
│   ├── config/              # Environment config loading & validation
│   ├── platform/
│   │   ├── database/        # PostgreSQL connection pool setup
│   │   └── http/            # Gin router & route registration
│   ├── project/             # Project domain (upcoming)
│   ├── shared/              # Shared utilities (UID generation)
│   ├── task/                # Task domain (upcoming)
│   └── user/                # User domain (controller, service, repository, model, dtos, errs)
├── migrations/              # Versioned SQL migrations
├── tests/                   # HTTP endpoint tests
├── compose.yml              # Docker Compose services (PostgreSQL)
└── .env                     # Local environment variables (not committed)
```

## Prerequisites

- [Go](https://go.dev/dl/) 1.27+
- [Docker Desktop](https://www.docker.com/products/docker-desktop/) (with `docker compose`)

## Getting Started

### 1. Configure Environment Variables

Create a `.env` file in the project root:

```env
PORT=8080
JWT_SECRET=replace-with-a-strong-random-secret
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=project_management
POSTGRES_PORT=5432
DATABASE_URL=postgres://postgres:postgres@localhost:5432/project_management?sslmode=disable
```

### 2. Start PostgreSQL with Docker

```bash
docker compose up -d postgres
```

Verify the container is healthy:

```bash
docker compose ps
```

### 3. Run Database Migrations

Apply the SQL migrations to the running Postgres container:

```bash
docker exec -i go_pm_postgres psql -U postgres -d project_management < migrations/000001_create_users_table.up.sql
```

*(Optional)* If you use [`golang-migrate`](https://github.com/golang-migrate/migrate):

```bash
migrate -path migrations -database "$DATABASE_URL" up
```

### 4. Run the API

```bash
go run ./cmd/api
```

The server listens on `http://localhost:8080` (or the configured `PORT`).

## Running Tests

```bash
go test ./...
```

## API Endpoints

| Method | Path | Description |
| :--- | :--- | :--- |
| `GET` | `/health` | Health check |
| `POST` | `/api/v1/users/register` | Register a new user and return a JWT |
| `POST` | `/api/v1/users/login` | Authenticate an existing user and return a JWT |
