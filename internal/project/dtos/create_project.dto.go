package dtos

import (
	"fmt"
	user_dtos "go-project-management/internal/user/dtos"
	"time"
)

type CreateProjectRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Status      string `json:"status" binding:"required" default:"active"`
	CreatedBy   string `json:"created_by" binding:"required"`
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
	if req.Title == "" {
		return fmt.Errorf("title is required")
	}
	if req.CreatedBy == "" {
		return fmt.Errorf("Unauthorized, Please create an account to create a project")
	}
	return nil
}