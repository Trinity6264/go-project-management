package interfaces

import (
	"context"
	"go-project-management/internal/project/dtos"
	"go-project-management/internal/project/model"
)

type Project interface {
	CreateProject(ctx context.Context, project *dtos.CreateProjectRequest, userId string) (*model.Project, error)
	GetAllProjects(ctx context.Context, projectId string) ([]model.Project, error)
	GetProjectByID(ctx context.Context, id string, userId string) (*model.Project, error)
	UpdateProject(ctx context.Context, id string, project *dtos.CreateProjectRequest, userId string) (*model.Project, error)
	DeleteProject(ctx context.Context, id string, userId string) error
	UpdateProjectStatus(ctx context.Context, id string, status string, userId string) (*model.Project, error)
}
