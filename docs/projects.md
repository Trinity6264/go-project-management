# Projects Feature

Handles project creation, listing, detail lookup, updates, status transitions, and deletion—all scoped to the authenticated owner (`created_by`).

## Layers

| Layer | File | Responsibility |
| :--- | :--- | :--- |
| Controller | `internal/project/controller/project_controller.go` | Protected HTTP handlers, JWT `user_id` extraction, error mapping |
| Service | `internal/project/service/project.go` | Request & status validation, `toProjectResponse` mapping with `Creator` |
| Interface | `internal/project/interfaces/project.go` | `Project` repository contract |
| Repository | `internal/project/repository/project.go` | Ownership-scoped `pgxpool` queries joining `users` for `Creator` |
| Model & DTOs | `internal/project/model/project.go`, `internal/project/dtos/create_project.dto.go` | `Project`, `CreateProjectRequest`, `CreateProjectResponse` |

## Database Table (`migrations/000002_create_projects_table.up.sql`)

- `id` (`UUID` PK, default `gen_random_uuid()`)
- `title` (`VARCHAR(255)`, `NOT NULL`)
- `description` (`TEXT`)
- `status` (`VARCHAR(50)`, `NOT NULL`, default `'active'`, `CHECK (status IN ('active', 'completed', 'archived'))`)
- `created_by` (`UUID`, `NOT NULL`, FK → `users(id)` `ON DELETE CASCADE`, indexed via `idx_projects_created_by`)
- `created_at`, `updated_at` (`TIMESTAMPTZ`, auto-updated by `update_projects_updated_at` trigger)

## Endpoints

All routes require `Authorization: Bearer <token>`:

- `POST /api/v1/projects` — Create a project (defaults to `'active'`) → `201 Created`
- `GET /api/v1/projects` — List projects owned by the current user → `200 OK`
- `GET /api/v1/projects/:id` — Get a project by ID → `200 OK` / `404 Not Found`
- `PUT /api/v1/projects/:id` — Update `title` and `description` → `200 OK` / `404 Not Found`
- `PATCH /api/v1/projects/:id/status` — Update `status` (`active`, `archived`, `completed`) → `200 OK` / `400 Bad Request`
- `DELETE /api/v1/projects/:id` — Delete a project → `200 OK` / `404 Not Found`

## `curl` Examples

```bash
# Create a project
PROJECT_ID=$(curl -s -X POST http://localhost:8080/api/v1/projects \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Backend API","description":"Build Go + Postgres service"}' | jq -r '.id')

# List your projects
curl -s http://localhost:8080/api/v1/projects \
  -H "Authorization: Bearer $TOKEN"

# Get a project by ID
curl -s http://localhost:8080/api/v1/projects/$PROJECT_ID \
  -H "Authorization: Bearer $TOKEN"

# Update project title & description
curl -s -X PUT http://localhost:8080/api/v1/projects/$PROJECT_ID \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Backend API v2","description":"Updated scope"}'

# Update project status (active | archived | completed)
curl -s -X PATCH http://localhost:8080/api/v1/projects/$PROJECT_ID/status \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status":"completed"}'

# Delete a project
curl -s -X DELETE http://localhost:8080/api/v1/projects/$PROJECT_ID \
  -H "Authorization: Bearer $TOKEN"
```
