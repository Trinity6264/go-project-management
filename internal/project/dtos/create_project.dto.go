package dtos

import (
	"go-project-management/internal/shared/errs"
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
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// validate input struct
func (req *CreateProjectRequest) Validate() error {
	req.Title = strings.TrimSpace(req.Title)
	if strings.TrimSpace(req.Title) == "" {
		return errs.ErrValidation
	}
	return nil
}
