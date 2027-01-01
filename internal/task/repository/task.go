package repository

import (
	"context"
	"go-project-management/internal/task/interfaces"
	"go-project-management/internal/task/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) interfaces.TaskRepository {
	return &TaskRepository{pool: pool}
}

func (r *TaskRepository) CreateTask(ctx context.Context, task *model.Task) (*model.Task, error) {
	query := `INSERT INTO tasks (title, description, status, priority, due_date, assignee_id, project_id, created_by) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING *`

	err := r.pool.QueryRow(ctx, query, task.Title, task.Description, task.Status, task.Priority, task.DueDate, task.AssignedTo, task.ProjectID, task.CreatedBy).Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority, &task.DueDate, &task.AssignedTo, &task.ProjectID, &task.CreatedBy)
	if err != nil {
		return nil, err
	}
	return task, nil
}

func (r *TaskRepository) UpdateTask(ctx context.Context, task *model.Task) (*model.Task, error) {
	query := `UPDATE tasks SET title = $1, description = $2, status = $3, priority = $4, due_date = $5, assignee_id = $6, project_id = $7, updated_by = $8 WHERE id = $9 RETURNING *`

	err := r.pool.QueryRow(ctx, query, task.Title, task.Description, task.Status, task.Priority, task.DueDate, task.AssignedTo, task.ProjectID, task.AssignedTo, task.ID).Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority, &task.DueDate, &task.AssignedTo, &task.ProjectID, &task.CreatedBy)
	if err != nil {
		return nil, err
	}
	return task, nil
}

func (r *TaskRepository) DeleteTask(ctx context.Context, id string, deletedBy string) (bool, error) {
	query := `UPDATE tasks SET deleted_at = NOW(), deleted_by = $1 WHERE id = $2 RETURNING deleted_at`

	err := r.pool.QueryRow(ctx, query, deletedBy, id).Scan()
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *TaskRepository) GetTaskByID(ctx context.Context, id string) (*model.Task, error) {
	var task model.Task
	query := `SELECT * FROM tasks WHERE id = $1`
	err := r.pool.QueryRow(ctx, query, id).Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority, &task.DueDate, &task.AssignedTo, &task.ProjectID, &task.CreatedBy)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TaskRepository) GetAllTasks(ctx context.Context) ([]model.Task, error) {
	query := `SELECT id, title, description, status, priority, due_date, project_id, assigned_to, created_by, created_at, updated_at FROM tasks`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []model.Task
	for rows.Next() {
		var task model.Task
		if err := rows.Scan(
			&task.ID, &task.Title, &task.Description, &task.Status,
			&task.Priority, &task.DueDate, &task.ProjectID, &task.AssignedTo,
			&task.CreatedBy, &task.CreatedAt, &task.UpdatedAt,
		); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}
