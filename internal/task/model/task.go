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

func (model *Task) NewTaskResponse() *dtos.TaskResponse {
	return &dtos.TaskResponse{
		ID:          model.ID,
		Title:       model.Title,
		Status:      model.Status,
		Priority:    model.Priority,
		DueDate:     model.DueDate,
		ProjectID:   model.ProjectID,
		AssignedTo:  model.AssignedTo,
		Description: model.Description,
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
		Assignee: &user_dtos.UserResponse{
			Id:    model.ID,
			Email: model.Assignee.Email,
			Name:  model.Assignee.Name,
		},
		CreatedBy: user_dtos.UserResponse{
			Id:    model.Creator.ID,
			Email: model.Creator.Email,
			Name:  model.Creator.Name,
		},
	}

}
