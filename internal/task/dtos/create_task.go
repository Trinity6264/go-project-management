package dtos

import (
	user_dtos "go-project-management/internal/user/dtos"
	"slices"
	"strings"
	"time"
)

var (
	StatusTodo       = "todo"
	StatusInProgress = "in_progress"
	StatusDone       = "done"

	PriorityLow    = "low"
	PriorityMedium = "medium"
	PriorityHigh   = "high"
)

type CreateTaskDTO struct {
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	Status      string    `json:"status" binding:"required"`
	Priority    string    `json:"priority" binding:"required"`
	DueDate     time.Time `json:"due_date" binding:"required"`
	ProjectID   string    `json:"project_id" binding:"required"`
	AssignedTo  *string   `json:"assigned_to" binding:"required"`
}

type TaskResponse struct {
	ID          string                  `json:"id"`
	Title       string                  `json:"title"`
	Description string                  `json:"description"`
	Status      string                  `json:"status"`
	Priority    string                  `json:"priority"`
	DueDate     *time.Time              `json:"due_date"`
	ProjectID   string                  `json:"project_id"`
	AssignedTo  *string                 `json:"assigned_to"`
	CreatedBy   user_dtos.UserResponse  `json:"created_by"`
	Assignee    *user_dtos.UserResponse `json:"assignee"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`
}

type ListTaskDTO struct {
	Tasks []TaskResponse `json:"tasks"`
	Total int64          `json:"total"`
}

type UpdateTaskDTO struct {
	Title       string    `json:"title" binding:"omitempty"`
	Description string    `json:"description" binding:"omitempty"`
	Status      string    `json:"status" binding:"omitempty"`
	Priority    string    `json:"priority" binding:"omitempty"`
	DueDate     time.Time `json:"due_date" binding:"omitempty"`
	ProjectID   string    `json:"project_id" binding:"omitempty"`
	AssignedTo  *string   `json:"assigned_to"`
}

// Trim normalizes whitespace on CreateTaskDTO fields.
func (t *CreateTaskDTO) Trim() {
	t.Title = strings.TrimSpace(t.Title)
	t.Description = strings.TrimSpace(t.Description)
	t.Status = strings.TrimSpace(t.Status)
	t.Priority = strings.TrimSpace(t.Priority)
	t.DueDate = t.DueDate.UTC()
	t.ProjectID = strings.TrimSpace(t.ProjectID)
	if t.AssignedTo != nil {
		trimmed := strings.TrimSpace(*t.AssignedTo)
		if trimmed == "" {
			t.AssignedTo = nil
		} else {
			t.AssignedTo = &trimmed
		}
	}
}

func (t *CreateTaskDTO) Validate() map[string]string {
	t.Trim()
	errs := make(map[string]string)
	if t.Title == "" {
		errs["title"] = "Title is required"
	}
	if t.Status == "" {
		t.Status = StatusTodo
	} else if !slices.Contains([]string{StatusTodo, StatusInProgress, StatusDone}, t.Status) {
		errs["status"] = "Status must be todo, in_progress, or done"
	}
	if t.Priority == "" {
		t.Priority = PriorityMedium
	} else if !slices.Contains([]string{PriorityLow, PriorityMedium, PriorityHigh}, t.Priority) {
		errs["priority"] = "Priority must be low, medium, or high"
	}
	if t.ProjectID == "" {
		errs["project_id"] = "Project ID is required"
	}
	return errs
}

// Trim normalizes whitespace on UpdateTaskDTO fields.
func (t *UpdateTaskDTO) Trim() {
	t.Title = strings.TrimSpace(t.Title)
	t.Description = strings.TrimSpace(t.Description)
	t.Status = strings.TrimSpace(t.Status)
	t.Priority = strings.TrimSpace(t.Priority)
	t.DueDate = t.DueDate.UTC()
	t.ProjectID = strings.TrimSpace(t.ProjectID)
	if t.AssignedTo != nil {
		trimmed := strings.TrimSpace(*t.AssignedTo)
		if trimmed == "" {
			t.AssignedTo = nil
		} else {
			t.AssignedTo = &trimmed
		}
	}
}

func (t *UpdateTaskDTO) Validate() map[string]string {
	t.Trim()
	errs := make(map[string]string)
	if t.Title == "" {
		errs["title"] = "Title is required"
	}
	if t.Status != "" && !slices.Contains([]string{StatusTodo, StatusInProgress, StatusDone}, t.Status) {
		errs["status"] = "Status must be todo, in_progress, or done"
	}
	if t.Priority != "" && !slices.Contains([]string{PriorityLow, PriorityMedium, PriorityHigh}, t.Priority) {
		errs["priority"] = "Priority must be low, medium, or high"
	}
	if t.ProjectID == "" {
		errs["project_id"] = "Project ID is required"
	}
	return errs
}
