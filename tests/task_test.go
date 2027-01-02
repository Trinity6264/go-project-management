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
	"go-project-management/internal/shared/errs"
	"go-project-management/internal/task/dtos"
	"go-project-management/internal/task/model"
	userModel "go-project-management/internal/user/model"
	userRepo "go-project-management/internal/user/repository"

	"github.com/gin-gonic/gin"
)

type testTaskRepo struct {
	tasks map[string]model.Task
}

func newTestTaskRepo() *testTaskRepo {
	return &testTaskRepo{tasks: make(map[string]model.Task)}
}

func (r *testTaskRepo) CreateTask(_ context.Context, task *model.Task) (*model.Task, error) {
	now := time.Now()
	t := *task
	t.ID = "task-123"
	t.CreatedAt = now
	t.UpdatedAt = now
	t.Creator = &userModel.User{ID: task.CreatedBy, Email: "alex@example.com", Name: "Alex", CreatedAt: now, UpdatedAt: now}
	r.tasks[t.ID] = t
	return &t, nil
}

func (r *testTaskRepo) UpdateTask(_ context.Context, task *model.Task) (*model.Task, error) {
	existing, ok := r.tasks[task.ID]
	if !ok || existing.ProjectID != task.ProjectID {
		return nil, errs.ErrTaskNotFound
	}
	existing.Title = task.Title
	existing.Description = task.Description
	r.tasks[task.ID] = existing
	return &existing, nil
}

func (r *testTaskRepo) DeleteTask(_ context.Context, id string, projectID string, deletedBy string) (bool, error) {
	t, ok := r.tasks[id]
	if !ok || t.ProjectID != projectID || t.CreatedBy != deletedBy {
		return false, errs.ErrTaskNotFound
	}
	delete(r.tasks, id)
	return true, nil
}

func (r *testTaskRepo) GetTaskByID(_ context.Context, id string, projectID string) (*model.Task, error) {
	t, ok := r.tasks[id]
	if !ok || t.ProjectID != projectID {
		return nil, errs.ErrTaskNotFound
	}
	return &t, nil
}

func (r *testTaskRepo) GetAllTasks(_ context.Context, projectID string) ([]model.Task, error) {
	var out []model.Task
	for _, t := range r.tasks {
		if t.ProjectID == projectID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (r *testTaskRepo) AssignTask(_ context.Context, taskID string, assignedTo string, assignedBy string, projectID string) (bool, error) {
	t, ok := r.tasks[taskID]
	if !ok || t.ProjectID != projectID || t.CreatedBy != assignedBy {
		return false, errs.ErrTaskNotFound
	}
	t.AssignedTo = &assignedTo
	t.Assignee = &userModel.User{ID: assignedTo, Email: "dev@example.com", Name: "Dev"}
	r.tasks[taskID] = t
	return true, nil
}

func (r *testTaskRepo) UnAssignTask(_ context.Context, taskID string, assignedBy string, projectID string) (bool, error) {
	t, ok := r.tasks[taskID]
	if !ok || t.ProjectID != projectID || t.CreatedBy != assignedBy {
		return false, errs.ErrTaskNotFound
	}
	t.AssignedTo = nil
	t.Assignee = nil
	r.tasks[taskID] = t
	return true, nil
}

func (r *testTaskRepo) ChangeStatus(_ context.Context, taskID string, status string, updatedBy string, projectID string) (bool, error) {
	t, ok := r.tasks[taskID]
	if !ok || t.ProjectID != projectID || t.CreatedBy != updatedBy {
		return false, errs.ErrTaskNotFound
	}
	t.Status = status
	r.tasks[taskID] = t
	return true, nil
}

func TestTaskEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "test-secret-key"

	router := httpserver.NewRouter(userRepo.NewInMemoryRepository(), nil, newTestTaskRepo(), nil, secret)
	token, err := auth.GenerateJWT("user-1", "alex@example.com", secret)
	if err != nil {
		t.Fatalf("failed to generate JWT: %v", err)
	}

	// 1. Create unassigned task returns 201
	req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/proj-1/tasks", bytes.NewBufferString(`{"title":"Write tests","status":"todo","priority":"high"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var created dtos.TaskResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to decode task response: %v", err)
	}
	if created.ID != "task-123" || created.Assignee != nil {
		t.Fatalf("unexpected task response: %+v", created)
	}

	// 2. List tasks returns 200
	req = httptest.NewRequest(http.MethodGet, "/api/v1/projects/proj-1/tasks", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 3. Assign & Unassign return 200
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/projects/proj-1/tasks/"+created.ID+"/assign", bytes.NewBufferString(`{"assigned_to":"user-2"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on assign, got %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPatch, "/api/v1/projects/proj-1/tasks/"+created.ID+"/unassign", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on unassign, got %d: %s", rec.Code, rec.Body.String())
	}

	// 4. Invalid status change returns 400, valid returns 200
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/projects/proj-1/tasks/"+created.ID+"/status", bytes.NewBufferString(`{"status":"invalid"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPatch, "/api/v1/projects/proj-1/tasks/"+created.ID+"/status", bytes.NewBufferString(`{"status":"done"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 5. Delete returns 200, subsequent GET returns 404
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/projects/proj-1/tasks/"+created.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/projects/proj-1/tasks/"+created.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}
