package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-project-management/internal/auth"
	httpserver "go-project-management/internal/platform/http"
	"go-project-management/internal/project/dtos"
	"go-project-management/internal/project/model"
	"go-project-management/internal/shared/errs"
	userModel "go-project-management/internal/user/model"
	userRepo "go-project-management/internal/user/repository"

	"github.com/gin-gonic/gin"
)

type testProjectRepo struct {
	projects map[string]model.Project
}

func newTestProjectRepo() *testProjectRepo {
	return &testProjectRepo{projects: make(map[string]model.Project)}
}

func (r *testProjectRepo) CreateProject(_ context.Context, project *dtos.CreateProjectRequest, userId string) (*model.Project, error) {
	now := time.Now()
	p := model.Project{
		ID:          "proj-123",
		Title:       project.Title,
		Description: project.Description,
		Status:      dtos.Active,
		CreatedBy:   userId,
		Creator:     userModel.User{ID: userId, Email: "alex@example.com", Name: "Alex", CreatedAt: now, UpdatedAt: now},
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	r.projects[p.ID] = p
	return &p, nil
}

func (r *testProjectRepo) GetAllProjects(_ context.Context, userId string) ([]model.Project, error) {
	var out []model.Project
	for _, p := range r.projects {
		if p.CreatedBy == userId {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *testProjectRepo) GetProjectByID(_ context.Context, id string, userId string) (*model.Project, error) {
	p, ok := r.projects[id]
	if !ok || p.CreatedBy != userId {
		return nil, errs.ErrProjectNotFound
	}
	return &p, nil
}

func (r *testProjectRepo) UpdateProject(_ context.Context, id string, project *dtos.CreateProjectRequest, userId string) (*model.Project, error) {
	p, ok := r.projects[id]
	if !ok || p.CreatedBy != userId {
		return nil, errs.ErrProjectNotFound
	}
	p.Title = project.Title
	p.Description = project.Description
	r.projects[id] = p
	return &p, nil
}

func (r *testProjectRepo) DeleteProject(_ context.Context, id string, userId string) error {
	p, ok := r.projects[id]
	if !ok || p.CreatedBy != userId {
		return errs.ErrProjectNotFound
	}
	delete(r.projects, id)
	return nil
}

func (r *testProjectRepo) UpdateProjectStatus(_ context.Context, id string, status string, userId string) (*model.Project, error) {
	p, ok := r.projects[id]
	if !ok || p.CreatedBy != userId {
		return nil, errs.ErrProjectNotFound
	}
	p.Status = status
	r.projects[id] = p
	return &p, nil
}

func TestProjectEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "test-secret-key"

	router := httpserver.NewRouter(userRepo.NewInMemoryRepository(), newTestProjectRepo(), nil, nil, secret)
	token, err := auth.GenerateJWT("user-1", "alex@example.com", secret)
	if err != nil {
		t.Fatalf("failed to generate JWT: %v", err)
	}

	// 1. Unauthenticated request returns 401
	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// 2. Create project returns 201
	req = httptest.NewRequest(http.MethodPost, "/api/v1/projects", bytes.NewBufferString(`{"title":"My Project","description":"Desc"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var created dtos.CreateProjectResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to decode project response: %v", err)
	}
	if created.ID != "proj-123" || created.CreatedBy.Id != "user-1" {
		t.Fatalf("unexpected project response: %+v", created)
	}

	// 3. Invalid status update returns 400
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/projects/"+created.ID+"/status", bytes.NewBufferString(`{"status":"invalid"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}

	// 4. Valid status update returns 200
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/projects/"+created.ID+"/status", bytes.NewBufferString(`{"status":"completed"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 5. Delete returns 200, subsequent GET returns 404
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/projects/"+created.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+created.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}
