package service

import (
	"context"
	"fmt"
	"go-project-management/internal/project/dtos"
	"go-project-management/internal/project/interfaces"
	"go-project-management/internal/project/model"
	"go-project-management/internal/shared/errs"
	user_dtos "go-project-management/internal/user/dtos"
	"slices"
)

type ProjectService struct {
	ProjectInterface interfaces.Project
}

func NewProjectService(projectInterface interfaces.Project) *ProjectService {
	return &ProjectService{ProjectInterface: projectInterface}
}

func toProjectResponse(p model.Project) dtos.CreateProjectResponse {
	return dtos.CreateProjectResponse{
		ID:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		Status:      p.Status,
		CreatedBy: user_dtos.UserResponse{
			Id:        p.Creator.ID,
			Email:     p.Creator.Email,
			Name:      p.Creator.Name,
			CreatedAt: p.Creator.CreatedAt,
			UpdatedAt: p.Creator.UpdatedAt,
		},
		TotalTasks: p.TotalTasks,
		CreatedAt:  p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

func (r *ProjectService) CreateProject(ctx context.Context, project *dtos.CreateProjectRequest, userId string) (*dtos.CreateProjectResponse, error) {
	if err := project.Validate(); err != nil {
		return nil, err
	}

	projectResponse, err := r.ProjectInterface.CreateProject(ctx, project, userId)
	if err != nil {
		return nil, err
	}

	res := toProjectResponse(*projectResponse)
	return &res, nil
}

func (r *ProjectService) GetAllProjects(ctx context.Context, userId string) ([]dtos.CreateProjectResponse, error) {
	projectResponse, err := r.ProjectInterface.GetAllProjects(ctx, userId)
	if err != nil {
		return nil, err
	}

	projects := make([]dtos.CreateProjectResponse, len(projectResponse))
	for i, project := range projectResponse {
		projects[i] = toProjectResponse(project)
	}
	return projects, nil
}

func (r *ProjectService) GetProjectByID(ctx context.Context, id string, userId string) (*dtos.CreateProjectResponse, error) {
	projectResponse, err := r.ProjectInterface.GetProjectByID(ctx, id, userId)
	if err != nil {
		return nil, err
	}

	res := toProjectResponse(*projectResponse)
	return &res, nil
}

func (r *ProjectService) UpdateProject(ctx context.Context, id string, project *dtos.CreateProjectRequest, userId string) (*dtos.CreateProjectResponse, error) {
	if err := project.Validate(); err != nil {
		return nil, err
	}

	projectResponse, err := r.ProjectInterface.UpdateProject(ctx, id, project, userId)
	if err != nil {
		return nil, err
	}

	res := toProjectResponse(*projectResponse)
	return &res, nil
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

	res := toProjectResponse(*projectResponse)
	return &res, nil
}
