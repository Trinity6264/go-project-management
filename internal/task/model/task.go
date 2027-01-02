package model

import (
	"go-project-management/internal/task/dtos"
	user_dtos "go-project-management/internal/user/dtos"
	userModel "go-project-management/internal/user/model"
	"time"
)

type Task struct {
	ID          string          `json:"id"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Status      string          `json:"status"`
	Priority    string          `json:"priority"`
	DueDate     *time.Time      `json:"due_date"`
	ProjectID   string          `json:"project_id"`
	AssignedTo  *string         `json:"assigned_to"`
	Assignee    *userModel.User `json:"assignee"`
	CreatedBy   string          `json:"created_by"`
	Creator     userModel.User  `json:"creator"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

func (t *Task) NewTaskResponse() *dtos.TaskResponse {
	var assignee *user_dtos.UserResponse
	if t.Assignee != nil {
		assignee = &user_dtos.UserResponse{
			Id:        t.Assignee.ID,
			Email:     t.Assignee.Email,
			Name:      t.Assignee.Name,
			CreatedAt: t.Assignee.CreatedAt,
			UpdatedAt: t.Assignee.UpdatedAt,
		}
	}

	return &dtos.TaskResponse{
		ID:          t.ID,
		Title:       t.Title,
		Status:      t.Status,
		Priority:    t.Priority,
		DueDate:     t.DueDate,
		ProjectID:   t.ProjectID,
		AssignedTo:  t.AssignedTo,
		Description: t.Description,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
		Assignee:    assignee,
		CreatedBy: user_dtos.UserResponse{
			Id:        t.Creator.ID,
			Email:     t.Creator.Email,
			Name:      t.Creator.Name,
			CreatedAt: t.Creator.CreatedAt,
			UpdatedAt: t.Creator.UpdatedAt,
		},
	}
}
