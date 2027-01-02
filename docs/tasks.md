# Tasks Feature

Handles task creation, listing, detail lookup, updates, and deletion nested under `/api/v1/projects/:id/tasks`.

## Layers

| Layer | File | Responsibility |
| :--- | :--- | :--- |
| Controller | `internal/task/controller/task_controller.go` | Protected HTTP handlers, `:id` / `:taskId` extraction, error mapping |
| Service | `internal/task/service/task.go` | Request validation (`ErrValidation`), model mapping, response formatting |
| Interface | `internal/task/interfaces/task.go` | `TaskRepository` contract |
| Repository | `internal/task/repository/task.go` | `pgxpool` CRUD joining `users` (`JOIN` for `Creator`, `LEFT JOIN` for nullable `Assignee`) |
| Model & DTOs | `internal/task/model/task.go`, `internal/task/dtos/create_task.go` | `Task`, `CreateTaskDTO`, `UpdateTaskDTO`, `TaskResponse`, `ListTaskDTO` |

## Database Table (`migrations/000003_create_tasks_table.up.sql`)

- `id` (`UUID` PK, default `gen_random_uuid()`)
- `title` (`VARCHAR(255)`, `NOT NULL`)
- `description` (`TEXT`)
- `status` (`VARCHAR(50)`, `NOT NULL`, default `'todo'`, `CHECK (status IN ('todo', 'in_progress', 'done'))`)
- `priority` (`VARCHAR(50)`, `NOT NULL`, default `'medium'`, `CHECK (priority IN ('low', 'medium', 'high'))`)
- `due_date` (`TIMESTAMPTZ`, nullable)
- `project_id` (`UUID`, `NOT NULL`, FK → `projects(id)` `ON DELETE CASCADE`, indexed)
- `assigned_to` (`UUID`, nullable, FK → `users(id)` `ON DELETE SET NULL`, indexed)
- `created_by` (`UUID`, `NOT NULL`, FK → `users(id)` `ON DELETE CASCADE`, indexed)
- `created_at`, `updated_at` (`TIMESTAMPTZ`, auto-updated by `update_tasks_updated_at` trigger)

## Endpoints

All routes require `Authorization: Bearer <token>`:

- `POST /api/v1/projects/:id/tasks` — Create a task in a project → `201 Created`
- `GET /api/v1/projects/:id/tasks` — List all tasks in a project → `200 OK`
- `GET /api/v1/projects/:id/tasks/:taskId` — Get a task by ID → `200 OK` / `404 Not Found`
- `PUT /api/v1/projects/:id/tasks/:taskId` — Update a task → `200 OK` / `404 Not Found`
- `PATCH /api/v1/projects/:id/tasks/:taskId/assign` — Assign a task to a user → `200 OK` / `404 Not Found`
- `PATCH /api/v1/projects/:id/tasks/:taskId/unassign` — Unassign a task → `200 OK` / `404 Not Found`
- `PATCH /api/v1/projects/:id/tasks/:taskId/status` — Change task status (`todo`, `in_progress`, `done`) → `200 OK` / `400 Bad Request`
- `DELETE /api/v1/projects/:id/tasks/:taskId` — Delete a task (creator only) → `200 OK` / `404 Not Found`

## `curl` Examples

```bash
# Create a task (status: todo | in_progress | done; priority: low | medium | high)
TASK_ID=$(curl -s -X POST http://localhost:8080/api/v1/projects/$PROJECT_ID/tasks \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Set up CI","description":"Add GitHub Actions","status":"todo","priority":"high","due_date":"2027-02-01T12:00:00Z"}' | jq -r '.id')

# List tasks in a project
curl -s http://localhost:8080/api/v1/projects/$PROJECT_ID/tasks \
  -H "Authorization: Bearer $TOKEN"

# Get a task by ID
curl -s http://localhost:8080/api/v1/projects/$PROJECT_ID/tasks/$TASK_ID \
  -H "Authorization: Bearer $TOKEN"

# Update a task
curl -s -X PUT http://localhost:8080/api/v1/projects/$PROJECT_ID/tasks/$TASK_ID \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Set up CI","description":"Add lint + tests","status":"in_progress","priority":"high","due_date":"2027-02-01T12:00:00Z"}'

# Assign a task to a user
curl -s -X PATCH http://localhost:8080/api/v1/projects/$PROJECT_ID/tasks/$TASK_ID/assign \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"assigned_to":"USER_UUID_HERE"}'

# Unassign a task
curl -s -X PATCH http://localhost:8080/api/v1/projects/$PROJECT_ID/tasks/$TASK_ID/unassign \
  -H "Authorization: Bearer $TOKEN"

# Change task status (todo | in_progress | done)
curl -s -X PATCH http://localhost:8080/api/v1/projects/$PROJECT_ID/tasks/$TASK_ID/status \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status":"done"}'

# Delete a task
curl -s -X DELETE http://localhost:8080/api/v1/projects/$PROJECT_ID/tasks/$TASK_ID \
  -H "Authorization: Bearer $TOKEN"
```
