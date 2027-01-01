package interfaces

import (
	"context"
	model "go-project-management/internal/task/model"
)

type TaskRepository interface {
	CreateTask(ctx context.Context, task *model.Task) (*model.Task, error)
	UpdateTask(ctx context.Context, task *model.Task) (*model.Task, error)
	DeleteTask(ctx context.Context, id string, projectID string, deletedBy string) (bool, error)
	GetTaskByID(ctx context.Context, id string, projectID string) (*model.Task, error)
	GetAllTasks(ctx context.Context, projectID string) ([]model.Task, error)
	AssignTask(ctx context.Context, taskID string, assignedTo string, assignedBy string, projectID string) (bool, error)
	UnAssignTask(ctx context.Context, taskID string, assignedBy string, projectID string) (bool, error)
	ChangeStatus(ctx context.Context, taskID string, status string, updatedBy string, projectID string) (bool, error)
}
