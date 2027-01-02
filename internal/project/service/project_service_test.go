package service

import (
	"context"
	"errors"
	"go-project-management/internal/project/dtos"
	"go-project-management/internal/project/model"
	"go-project-management/internal/shared/errs"
	userModel "go-project-management/internal/user/model"
	"testing"
	"time"
)

type fakeProjectRepo struct {
	projects map[string]model.Project
}

func newFakeProjectRepo() *fakeProjectRepo {
	return &fakeProjectRepo{projects: make(map[string]model.Project)}
}

func (f *fakeProjectRepo) CreateProject(_ context.Context, project *dtos.CreateProjectRequest, userId string) (*model.Project, error) {
	now := time.Now()
	p := model.Project{
		ID:          "proj-1",
		Title:       project.Title,
		Description: project.Description,
		Status:      dtos.Active,
		CreatedBy:   userId,
		Creator:     userModel.User{ID: userId, Email: "alex@example.com", Name: "Alex", CreatedAt: now, UpdatedAt: now},
		TotalTasks:  0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	f.projects[p.ID] = p
	return &p, nil
}

func (f *fakeProjectRepo) GetAllProjects(_ context.Context, userId string) ([]model.Project, error) {
	var out []model.Project
	for _, p := range f.projects {
		if p.CreatedBy == userId {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakeProjectRepo) GetProjectByID(_ context.Context, id string, userId string) (*model.Project, error) {
	p, ok := f.projects[id]
	if !ok || p.CreatedBy != userId {
		return nil, errs.ErrProjectNotFound
	}
	return &p, nil
}

func (f *fakeProjectRepo) UpdateProject(_ context.Context, id string, project *dtos.CreateProjectRequest, userId string) (*model.Project, error) {
	p, ok := f.projects[id]
	if !ok || p.CreatedBy != userId {
		return nil, errs.ErrProjectNotFound
	}
	p.Title = project.Title
	p.Description = project.Description
	f.projects[id] = p
	return &p, nil
}

func (f *fakeProjectRepo) DeleteProject(_ context.Context, id string, userId string) error {
	p, ok := f.projects[id]
	if !ok || p.CreatedBy != userId {
		return errs.ErrProjectNotFound
	}
	delete(f.projects, id)
	return nil
}

func (f *fakeProjectRepo) UpdateProjectStatus(_ context.Context, id string, status string, userId string) (*model.Project, error) {
	p, ok := f.projects[id]
	if !ok || p.CreatedBy != userId {
		return nil, errs.ErrProjectNotFound
	}
	p.Status = status
	f.projects[id] = p
	return &p, nil
}

func TestProjectServiceLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := NewProjectService(newFakeProjectRepo())

	// Validation failure on empty title
	if _, err := svc.CreateProject(ctx, &dtos.CreateProjectRequest{Title: "   "}, "user-1"); !errors.Is(err, errs.ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}

	// Create valid project
	created, err := svc.CreateProject(ctx, &dtos.CreateProjectRequest{Title: "API", Description: "Go backend"}, "user-1")
	if err != nil {
		t.Fatalf("expected no error creating project, got %v", err)
	}
	if created.Status != dtos.Active || created.CreatedBy.Id != "user-1" {
		t.Fatalf("unexpected created project: %+v", created)
	}

	// Ownership enforced on GetProjectByID
	if _, err := svc.GetProjectByID(ctx, created.ID, "other-user"); !errors.Is(err, errs.ErrProjectNotFound) {
		t.Fatalf("expected ErrProjectNotFound for other user, got %v", err)
	}

	// Invalid status rejected
	if _, err := svc.UpdateProjectStatus(ctx, created.ID, "invalid", "user-1"); !errors.Is(err, errs.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid status, got %v", err)
	}

	// Valid status update succeeds
	updated, err := svc.UpdateProjectStatus(ctx, created.ID, dtos.Completed, "user-1")
	if err != nil || updated.Status != dtos.Completed {
		t.Fatalf("expected status completed, got %+v (err=%v)", updated, err)
	}

	// Delete succeeds, second delete returns ErrProjectNotFound
	if err := svc.DeleteProject(ctx, created.ID, "user-1"); err != nil {
		t.Fatalf("expected no error deleting project, got %v", err)
	}
	if err := svc.DeleteProject(ctx, created.ID, "user-1"); !errors.Is(err, errs.ErrProjectNotFound) {
		t.Fatalf("expected ErrProjectNotFound on second delete, got %v", err)
	}
}
