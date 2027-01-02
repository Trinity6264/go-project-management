package service

import (
	"context"
	"errors"
	"go-project-management/internal/shared/errs"
	"go-project-management/internal/task/dtos"
	"go-project-management/internal/task/model"
	userModel "go-project-management/internal/user/model"
	"testing"
	"time"
)

type fakeTaskRepo struct {
	tasks map[string]model.Task
}

func newFakeTaskRepo() *fakeTaskRepo {
	return &fakeTaskRepo{tasks: make(map[string]model.Task)}
}

func (f *fakeTaskRepo) CreateTask(_ context.Context, task *model.Task) (*model.Task, error) {
	now := time.Now()
	t := *task
	t.ID = "task-1"
	t.CreatedAt = now
	t.UpdatedAt = now
	t.Creator = &userModel.User{ID: task.CreatedBy, Email: "alex@example.com", Name: "Alex", CreatedAt: now, UpdatedAt: now}
	f.tasks[t.ID] = t
	return &t, nil
}

func (f *fakeTaskRepo) UpdateTask(_ context.Context, task *model.Task) (*model.Task, error) {
	existing, ok := f.tasks[task.ID]
	if !ok || existing.ProjectID != task.ProjectID {
		return nil, errs.ErrTaskNotFound
	}
	existing.Title = task.Title
	existing.Description = task.Description
	if task.Status != "" {
		existing.Status = task.Status
	}
	if task.Priority != "" {
		existing.Priority = task.Priority
	}
	f.tasks[task.ID] = existing
	return &existing, nil
}

func (f *fakeTaskRepo) DeleteTask(_ context.Context, id string, projectID string, deletedBy string) (bool, error) {
	t, ok := f.tasks[id]
	if !ok || t.ProjectID != projectID || t.CreatedBy != deletedBy {
		return false, errs.ErrTaskNotFound
	}
	delete(f.tasks, id)
	return true, nil
}

func (f *fakeTaskRepo) GetTaskByID(_ context.Context, id string, projectID string) (*model.Task, error) {
	t, ok := f.tasks[id]
	if !ok || t.ProjectID != projectID {
		return nil, errs.ErrTaskNotFound
	}
	return &t, nil
}

func (f *fakeTaskRepo) GetAllTasks(_ context.Context, projectID string) ([]model.Task, error) {
	var out []model.Task
	for _, t := range f.tasks {
		if t.ProjectID == projectID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeTaskRepo) AssignTask(_ context.Context, taskID string, assignedTo string, assignedBy string, projectID string) (bool, error) {
	t, ok := f.tasks[taskID]
	if !ok || t.ProjectID != projectID || t.CreatedBy != assignedBy {
		return false, errs.ErrTaskNotFound
	}
	t.AssignedTo = &assignedTo
	t.Assignee = &userModel.User{ID: assignedTo, Email: "dev@example.com", Name: "Dev"}
	f.tasks[taskID] = t
	return true, nil
}

func (f *fakeTaskRepo) UnAssignTask(_ context.Context, taskID string, assignedBy string, projectID string) (bool, error) {
	t, ok := f.tasks[taskID]
	if !ok || t.ProjectID != projectID || t.CreatedBy != assignedBy {
		return false, errs.ErrTaskNotFound
	}
	t.AssignedTo = nil
	t.Assignee = nil
	f.tasks[taskID] = t
	return true, nil
}

func (f *fakeTaskRepo) ChangeStatus(_ context.Context, taskID string, status string, updatedBy string, projectID string) (bool, error) {
	t, ok := f.tasks[taskID]
	if !ok || t.ProjectID != projectID || t.CreatedBy != updatedBy {
		return false, errs.ErrTaskNotFound
	}
	t.Status = status
	f.tasks[taskID] = t
	return true, nil
}

func TestTaskServiceLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := NewTaskService(newFakeTaskRepo())

	// Empty project returns empty slice
	list, err := svc.ListTasks(ctx, "proj-1", &dtos.ListTaskDTO{})
	if err != nil || len(list) != 0 {
		t.Fatalf("expected empty list, got %+v (err=%v)", list, err)
	}

	// Validation failure returns ErrValidation
	if _, err := svc.CreateTask(ctx, &dtos.CreateTaskDTO{Title: ""}, "user-1", "proj-1"); !errors.Is(err, errs.ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}

	// Create valid task (defaults status=todo, priority=medium)
	created, err := svc.CreateTask(ctx, &dtos.CreateTaskDTO{Title: "Write tests"}, "user-1", "proj-1")
	if err != nil {
		t.Fatalf("expected no error creating task, got %v", err)
	}
	if created.Status != dtos.StatusTodo || created.Priority != dtos.PriorityMedium || created.Assignee != nil {
		t.Fatalf("unexpected created task: %+v", created)
	}

	// Assign with empty user ID returns ErrValidation
	if err := svc.AssignTask(ctx, created.ID, "  ", "user-1", "proj-1"); !errors.Is(err, errs.ErrValidation) {
		t.Fatalf("expected ErrValidation for empty assignee, got %v", err)
	}

	// Assign & Unassign succeed
	if err := svc.AssignTask(ctx, created.ID, "user-2", "user-1", "proj-1"); err != nil {
		t.Fatalf("expected assign to succeed, got %v", err)
	}
	if err := svc.UnAssignTask(ctx, created.ID, "user-1", "proj-1"); err != nil {
		t.Fatalf("expected unassign to succeed, got %v", err)
	}

	// Invalid status change returns ErrValidation
	if err := svc.ChangeStatus(ctx, created.ID, "invalid", "user-1", "proj-1"); !errors.Is(err, errs.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid status, got %v", err)
	}
	if err := svc.ChangeStatus(ctx, created.ID, dtos.StatusDone, "user-1", "proj-1"); err != nil {
		t.Fatalf("expected status change to succeed, got %v", err)
	}

	// Delete succeeds
	if err := svc.DeleteTask(ctx, created.ID, "proj-1", "user-1"); err != nil {
		t.Fatalf("expected delete to succeed, got %v", err)
	}
	if _, err := svc.GetTaskByID(ctx, created.ID, "proj-1"); !errors.Is(err, errs.ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound after delete, got %v", err)
	}
}
