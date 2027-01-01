package dtos

import (
	userModel "go-project-management/internal/user/model"
	"strings"
	"time"
)

type CreateTaskDTO struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
	DueDate     string `json:"due_date"`
	ProjectID   string `json:"project_id"`
	AssignedTo  string `json:"assigned_to"`
	CreatedBy   string `json:"created_by"`
}

type TaskResponse struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Status      string         `json:"status"`
	Priority    string         `json:"priority"`
	DueDate     *time.Time     `json:"due_date"`
	ProjectID   string         `json:"project_id"`
	AssignedTo  string         `json:"assigned_to"`
	CreatedBy   string         `json:"created_by"`
	Creator     userModel.User `json:"creator"`
	Assignee    userModel.User `json:"assignee"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type ListTaskDTO struct {
	Tasks []TaskResponse `json:"tasks"`
	Total int64          `json:"total"`
}

type UpdateTaskDTO struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
	DueDate     string `json:"due_date"`
	ProjectID   string `json:"project_id"`
	AssignedTo  string `json:"assigned_to"`
	CreatedBy   string `json:"created_by"`
}

// validate and trim
func (t *CreateTaskDTO) Trim() {
	t.Title = strings.TrimSpace(t.Title)
	t.Description = strings.TrimSpace(t.Description)
	t.Status = strings.TrimSpace(t.Status)
	t.Priority = strings.TrimSpace(t.Priority)
	t.DueDate = strings.TrimSpace(t.DueDate)
	t.ProjectID = strings.TrimSpace(t.ProjectID)
	t.AssignedTo = strings.TrimSpace(t.AssignedTo)
	t.CreatedBy = strings.TrimSpace(t.CreatedBy)
}

func (t CreateTaskDTO) Validate() map[string]string {
	t.Trim()
	errors := make(map[string]string)
	if t.Title == "" {
		errors["title"] = "Title is required"
	}
	if t.Description == "" {
		errors["description"] = "Description is required"
	}
	if t.Status == "" {
		errors["status"] = "Status is required"
	}
	if t.Priority == "" {
		errors["priority"] = "Priority is required"
	}
	if t.DueDate == "" {
		errors["due_date"] = "Due date is required"
	}
	if t.ProjectID == "" {
		errors["project_id"] = "Project ID is required"
	}
	if t.AssignedTo == "" {
		errors["assigned_to"] = "Assigned to is required"
	}
	if t.CreatedBy == "" {
		errors["created_by"] = "Created by is required"
	}
	return errors
}

// update task validation and trim

func (t *UpdateTaskDTO) Trim() {
	t.ID = strings.TrimSpace(t.ID)
	t.Title = strings.TrimSpace(t.Title)
	t.Description = strings.TrimSpace(t.Description)
	t.Status = strings.TrimSpace(t.Status)
	t.Priority = strings.TrimSpace(t.Priority)
	t.DueDate = strings.TrimSpace(t.DueDate)
	t.ProjectID = strings.TrimSpace(t.ProjectID)
	t.AssignedTo = strings.TrimSpace(t.AssignedTo)
	t.CreatedBy = strings.TrimSpace(t.CreatedBy)
}

func (t UpdateTaskDTO) Validate() map[string]string {
	t.Trim()
	errors := make(map[string]string)
	if t.ID == "" {
		errors["id"] = "ID is required"
	}
	if t.Title == "" {
		errors["title"] = "Title is required"
	}
	if t.Description == "" {
		errors["description"] = "Description is required"
	}
	if t.Status == "" {
		errors["status"] = "Status is required"
	}
	if t.Priority == "" {
		errors["priority"] = "Priority is required"
	}
	if t.DueDate == "" {
		errors["due_date"] = "Due date is required"
	}
	if t.ProjectID == "" {
		errors["project_id"] = "Project ID is required"
	}
	if t.AssignedTo == "" {
		errors["assigned_to"] = "Assigned to is required"
	}
	if t.CreatedBy == "" {
		errors["created_by"] = "Created by is required"
	}
	return errors
}
