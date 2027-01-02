package repository

import (
	"context"
	"errors"
	"go-project-management/internal/shared/errs"
	"go-project-management/internal/task/model"
	userModel "go-project-management/internal/user/model"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

const taskWithUsersColumns = `
	t.id, t.title, t.description, t.status, t.priority, t.due_date,
	t.project_id, t.assigned_to, t.created_by, t.created_at, t.updated_at,
	c.id, c.email, c.name, c.created_at, c.updated_at,
	a.id, a.email, a.name, a.created_at, a.updated_at
`

func scanTask(scanner interface{ Scan(dest ...any) error }) (*model.Task, error) {
	task := model.Task{
		Creator: &userModel.User{},
	}
	var (
		assigneeID        *string
		assigneeEmail     *string
		assigneeName      *string
		assigneeCreatedAt *time.Time
		assigneeUpdatedAt *time.Time
	)

	err := scanner.Scan(
		&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority, &task.DueDate,
		&task.ProjectID, &task.AssignedTo, &task.CreatedBy, &task.CreatedAt, &task.UpdatedAt,
		&task.Creator.ID, &task.Creator.Email, &task.Creator.Name, &task.Creator.CreatedAt, &task.Creator.UpdatedAt,
		&assigneeID, &assigneeEmail, &assigneeName, &assigneeCreatedAt, &assigneeUpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if assigneeID != nil {
		task.Assignee = &userModel.User{
			ID:        *assigneeID,
			Email:     derefString(assigneeEmail),
			Name:      derefString(assigneeName),
			CreatedAt: derefTime(assigneeCreatedAt),
			UpdatedAt: derefTime(assigneeUpdatedAt),
		}
	}

	return &task, nil
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}

func (r *TaskRepository) CreateTask(ctx context.Context, task *model.Task) (*model.Task, error) {
	query := `
		WITH inserted AS (
			INSERT INTO tasks (title, description, status, priority, due_date, project_id, assigned_to, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id, title, description, status, priority, due_date, project_id, assigned_to, created_by, created_at, updated_at
		)
		SELECT ` + taskWithUsersColumns + `
		FROM inserted t
		JOIN users c ON c.id = t.created_by
		LEFT JOIN users a ON a.id = t.assigned_to`

	return scanTask(r.pool.QueryRow(ctx, query,
		task.Title, task.Description, task.Status, task.Priority,
		task.DueDate, task.ProjectID, task.AssignedTo, task.CreatedBy,
	))
}

func (r *TaskRepository) UpdateTask(ctx context.Context, task *model.Task) (*model.Task, error) {
	query := `
		WITH updated AS (
			UPDATE tasks
			SET title = $1, description = $2, status = $3, priority = $4, due_date = $5, assigned_to = $6, updated_at = NOW()
			WHERE id = $7 AND project_id = $8
			RETURNING id, title, description, status, priority, due_date, project_id, assigned_to, created_by, created_at, updated_at
		)
		SELECT ` + taskWithUsersColumns + `
		FROM updated t
		JOIN users c ON c.id = t.created_by
		LEFT JOIN users a ON a.id = t.assigned_to`

	updated, err := scanTask(r.pool.QueryRow(ctx, query,
		task.Title, task.Description, task.Status, task.Priority,
		task.DueDate, task.AssignedTo, task.ID, task.ProjectID,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrTaskNotFound
		}
		return nil, err
	}
	return updated, nil
}

func (r *TaskRepository) DeleteTask(ctx context.Context, id string, projectID string, deletedBy string) (bool, error) {
	query := `DELETE FROM tasks WHERE id = $1 AND project_id = $2 AND created_by = $3`

	tag, err := r.pool.Exec(ctx, query, id, projectID, deletedBy)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, errs.ErrTaskNotFound
	}
	return true, nil
}

func (r *TaskRepository) GetTaskByID(ctx context.Context, id string, projectID string) (*model.Task, error) {
	query := `
		SELECT ` + taskWithUsersColumns + `
		FROM tasks t
		JOIN users c ON c.id = t.created_by
		LEFT JOIN users a ON a.id = t.assigned_to
		WHERE t.id = $1 AND t.project_id = $2`

	task, err := scanTask(r.pool.QueryRow(ctx, query, id, projectID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrTaskNotFound
		}
		return nil, err
	}
	return task, nil
}

func (r *TaskRepository) GetAllTasks(ctx context.Context, projectID string) ([]model.Task, error) {
	query := `
		SELECT ` + taskWithUsersColumns + `
		FROM tasks t
		JOIN users c ON c.id = t.created_by
		LEFT JOIN users a ON a.id = t.assigned_to
		WHERE t.project_id = $1`

	rows, err := r.pool.Query(ctx, query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []model.Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *TaskRepository) AssignTask(ctx context.Context, taskID string, assignedTo string, assignedBy string, projectID string) (bool, error) {
	query := `UPDATE tasks SET assigned_to = $1, updated_at = NOW() WHERE id = $2 AND created_by = $3 AND project_id = $4`

	tag, err := r.pool.Exec(ctx, query, assignedTo, taskID, assignedBy, projectID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23503":
				return false, errs.ErrUserNotFound
			case "22P02":
				return false, errs.ErrValidation
			}
		}
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, errs.ErrTaskNotFound
	}
	return true, nil
}

func (r *TaskRepository) UnAssignTask(ctx context.Context, taskID string, assignedBy string, projectID string) (bool, error) {
	query := `UPDATE tasks SET assigned_to = NULL, updated_at = NOW() WHERE id = $1 AND created_by = $2 AND project_id = $3`

	tag, err := r.pool.Exec(ctx, query, taskID, assignedBy, projectID)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, errs.ErrTaskNotFound
	}
	return true, nil
}

func (r *TaskRepository) ChangeStatus(ctx context.Context, taskID string, status string, updatedBy string, projectID string) (bool, error) {
	query := `UPDATE tasks SET status = $1, updated_at = NOW() WHERE id = $2 AND created_by = $3 AND project_id = $4`

	tag, err := r.pool.Exec(ctx, query, status, taskID, updatedBy, projectID)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, errs.ErrTaskNotFound
	}
	return true, nil
}
