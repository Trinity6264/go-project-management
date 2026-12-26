package dtos

import (
	"fmt"
	user_dtos "go-project-management/internal/user/dtos"
	"strings"
	"time"
)

var (
	Active    = "active"
	Archived  = "archived"
	Completed = "completed"
)

type CreateProjectRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

type CreateProjectResponse struct {
	ID          string                 `json:"id"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Status      string                 `json:"status"`
	CreatedBy   user_dtos.UserResponse `json:"created_by"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// validate input struct
func (req *CreateProjectRequest) Validate() error {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return fmt.Errorf("title is required")
	}
	return nil
}
