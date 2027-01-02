package model

import (
	userModel "go-project-management/internal/user/model"
	"time"
)

type Project struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Status      string         `json:"status"`
	CreatedBy   string         `json:"created_by"`
	Creator     userModel.User `json:"creator"`
	TotalTasks  int64          `json:"total_tasks"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}
