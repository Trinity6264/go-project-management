package service

import (
	"context"
	"fmt"
	"go-project-management/internal/project/dtos"
	"go-project-management/internal/project/interfaces"
	"go-project-management/internal/shared/errs"
	"slices"
)

type ProjectService struct {
	ProjectInterface interfaces.Project
}

func NewProjectService(projectInterface interfaces.Project) *ProjectService {
	return &ProjectService{ProjectInterface: projectInterface}
}

func (r *ProjectService) CreateProject(ctx context.Context, project *dtos.CreateProjectRequest, userId string) (*dtos.CreateProjectResponse, error) {

	if err := project.Validate(); err != nil {
		return nil, err
	}

	projectResponse, err := r.ProjectInterface.CreateProject(ctx, project, userId)
	if err != nil {
		return nil, err
	}

	pro := &dtos.CreateProjectResponse{
		ID:          projectResponse.ID,
		Title:       projectResponse.Title,
		Description: projectResponse.Description,
		Status:      projectResponse.Status,
		CreatedAt:   projectResponse.CreatedAt,
		UpdatedAt:   projectResponse.UpdatedAt,
		CreatedBy:   userId,
	}
	return pro, nil
}

func (r *ProjectService) GetAllProjects(ctx context.Context, userId string) ([]dtos.CreateProjectResponse, error) {
	projectResponse, err := r.ProjectInterface.GetAllProjects(ctx, userId)
	if err != nil {
		return nil, err
	}
	projects := make([]dtos.CreateProjectResponse, len(projectResponse))
	for i, project := range projectResponse {
		projects[i] = dtos.CreateProjectResponse{
			ID:          project.ID,
			Title:       project.Title,
			Description: project.Description,
			Status:      project.Status,
			CreatedAt:   project.CreatedAt,
			UpdatedAt:   project.UpdatedAt,
			CreatedBy:   userId,
		}
	}
	return projects, nil
}

func (r *ProjectService) GetProjectByID(ctx context.Context, id string, userId string) (*dtos.CreateProjectResponse, error) {
	projectResponse, err := r.ProjectInterface.GetProjectByID(ctx, id, userId)
	if err != nil {
		return nil, err
	}
	project := dtos.CreateProjectResponse{
		ID:          projectResponse.ID,
		Title:       projectResponse.Title,
		Description: projectResponse.Description,
		Status:      projectResponse.Status,
		CreatedAt:   projectResponse.CreatedAt,
		UpdatedAt:   projectResponse.UpdatedAt,
		CreatedBy:   userId,
	}

	return &project, nil
}

func (r *ProjectService) UpdateProject(ctx context.Context, id string, project *dtos.CreateProjectRequest, userId string) (*dtos.CreateProjectResponse, error) {
	if err := project.Validate(); err != nil {
		return nil, err
	}

	projectResponse, err := r.ProjectInterface.UpdateProject(ctx, id, project, userId)
	if err != nil {
		return nil, err
	}

	pro := &dtos.CreateProjectResponse{
		ID:          projectResponse.ID,
		Title:       projectResponse.Title,
		Description: projectResponse.Description,
		Status:      projectResponse.Status,
		CreatedAt:   projectResponse.CreatedAt,
		UpdatedAt:   projectResponse.UpdatedAt,
		CreatedBy:   userId,
	}
	return pro, nil
}

func (r *ProjectService) DeleteProject(ctx context.Context, id string, userId string) error {
	return r.ProjectInterface.DeleteProject(ctx, id, userId)
}

func (r *ProjectService) UpdateProjectStatus(ctx context.Context, id string, status string, userId string) (*dtos.CreateProjectResponse, error) {

	if !slices.Contains([]string{dtos.Active, dtos.Archived, dtos.Completed}, status) {
		return nil, fmt.Errorf("%w: invalid status", errs.ErrValidation)
	}

	projectResponse, err := r.ProjectInterface.UpdateProjectStatus(ctx, id, status, userId)
	if err != nil {
		return nil, err
	}

	pro := &dtos.CreateProjectResponse{
		ID:          projectResponse.ID,
		Title:       projectResponse.Title,
		Description: projectResponse.Description,
		Status:      projectResponse.Status,
		CreatedAt:   projectResponse.CreatedAt,
		UpdatedAt:   projectResponse.UpdatedAt,
		CreatedBy:   userId,
	}
	return pro, nil
}
