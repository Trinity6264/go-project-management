package interfaces

import (
	"context"
	"go-project-management/internal/project/dtos"
)

type Project interface {
	CreateProject(ctx context.Context, project *dtos.CreateProjectRequest) (*dtos.CreateProjectResponse, error)
	GetAllProjects(ctx context.Context, projectId string) ([]dtos.CreateProjectResponse, error)
	GetProjectByID(ctx context.Context, id string) (*dtos.CreateProjectResponse, error)
	UpdateProject(ctx context.Context, id string, project *dtos.CreateProjectRequest) (*dtos.CreateProjectResponse, error)
	DeleteProject(ctx context.Context, id string) error
}