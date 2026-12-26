package service

import (
	"context"
	"go-project-management/internal/project/dtos"
	"go-project-management/internal/project/interfaces"
)

type ProjectService struct {
	ProjectInterface interfaces.Project
}

func NewProjectService(projectInterface interfaces.Project) *ProjectService {
	return &ProjectService{ProjectInterface: projectInterface}
}

func (r *ProjectService) CreateProject(ctx context.Context, project *dtos.CreateProjectRequest) (*dtos.CreateProjectResponse, error) {
	projectResponse, err := r.ProjectInterface.CreateProject(ctx, project)
	if err != nil {
		return nil, err
	}
	return projectResponse, nil
}

func (r *ProjectService) GetAllProjects(ctx context.Context, projectId string) ([]dtos.CreateProjectResponse, error) {
	projectResponse, err := r.ProjectInterface.GetAllProjects(ctx, projectId)
	if err != nil {
		return nil, err
	}
	return projectResponse, nil
}

func (r *ProjectService) GetProjectByID(ctx context.Context, id string) (*dtos.CreateProjectResponse, error) {
	projectResponse, err := r.ProjectInterface.GetProjectByID(ctx, id)
	if err != nil {
		return nil, err
	}
	project := dtos.CreateProjectResponse{
		ID:          projectResponse.ID,
		Title:       projectResponse.Title,
		Description: projectResponse.Description,
		Status:      projectResponse.Status,
		CreatedBy:   projectResponse.CreatedBy,
		CreatedAt:   projectResponse.CreatedAt,
		UpdatedAt:   projectResponse.UpdatedAt,
	}

	return &project, nil
}

func (r *ProjectService) UpdateProject(ctx context.Context, id string, project *dtos.CreateProjectRequest) (*dtos.CreateProjectResponse, error) {
	return r.ProjectInterface.UpdateProject(ctx, id, project)
}

func (r *ProjectService) DeleteProject(ctx context.Context, id string) error {
	return r.ProjectInterface.DeleteProject(ctx, id)
}
