package model

import (
	userModel "go-project-management/internal/user/model"
	"time"
)

type Task struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Status      string         `json:"status"`
	Priority    string         `json:"priority"`
	DueDate     *time.Time     `json:"due_date"`
	ProjectID   string         `json:"project_id"`
	AssignedTo  string         `json:"assigned_to"`
	Assignee    userModel.User `json:"assignee"`
	CreatedBy   string         `json:"created_by"`
	Creator     userModel.User `json:"creator"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}
