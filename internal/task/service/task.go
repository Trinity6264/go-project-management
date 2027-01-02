package service

import (
	"context"
	"fmt"
	"go-project-management/internal/shared/errs"
	"go-project-management/internal/task/dtos"
	"go-project-management/internal/task/interfaces"
	"go-project-management/internal/task/model"
	"slices"
	"strings"
	"time"
)

type TaskService struct {
	repo interfaces.TaskRepository
}

func NewTaskService(repo interfaces.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) CreateTask(ctx context.Context, task *dtos.CreateTaskDTO, userID string, projectID string) (*dtos.TaskResponse, error) {
	// validate task
	validationErrors := task.Validate()
	if len(validationErrors) > 0 {
		return nil, errs.ErrValidation
	}

	modelTask := model.Task{
		Title:       task.Title,
		Status:      task.Status,
		CreatedBy:   userID,
		AssignedTo:  task.AssignedTo,
		Description: task.Description,
		ProjectID:   projectID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Priority:    task.Priority,
		DueDate:     task.DueDate,
	}

	// create task
	taskValue, err := s.repo.CreateTask(ctx, &modelTask)
	if err != nil {
		return nil, err
	}

	taskResponse := taskValue.NewTaskResponse()
	return taskResponse, nil
}

func (s *TaskService) ListTasks(ctx context.Context, projectID string, listTaskDTO *dtos.ListTaskDTO) ([]dtos.TaskResponse, error) {

	task, err := s.repo.GetAllTasks(ctx, projectID)
	if err != nil {
		return nil, err
	}

	if len(task) == 0 {
		return []dtos.TaskResponse{}, nil
	}

	// map list task to list task response
	var taskResponses []dtos.TaskResponse
	for _, task := range task {
		taskResponses = append(taskResponses, *task.NewTaskResponse())
	}

	return taskResponses, nil
}

func (s *TaskService) GetTaskByID(ctx context.Context, taskID string, projectID string) (*dtos.TaskResponse, error) {
	task, err := s.repo.GetTaskByID(ctx, taskID, projectID)
	if err != nil {
		return nil, err
	}

	if task == nil {
		return nil, errs.ErrTaskNotFound
	}

	return task.NewTaskResponse(), nil
}

func (s *TaskService) UpdateTask(ctx context.Context, task *dtos.UpdateTaskDTO, taskID string, projectID string) (*dtos.TaskResponse, error) {
	// validate task
	validationErrors := task.Validate()
	if len(validationErrors) > 0 {
		return nil, errs.ErrValidation
	}

	taskModel := model.Task{
		ID:          taskID,
		Title:       task.Title,
		AssignedTo:  task.AssignedTo,
		Description: task.Description,
		Priority:    task.Priority,
		DueDate:     task.DueDate,
		UpdatedAt:   time.Now(),
		ProjectID:   projectID,
		Status:      task.Status,
	}

	taskValue, err := s.repo.UpdateTask(ctx, &taskModel)
	if err != nil {
		return nil, err
	}

	taskResponse := taskValue.NewTaskResponse()
	return taskResponse, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, taskID string, projectID string, userId string) error {
	task, err := s.repo.GetTaskByID(ctx, taskID, projectID)
	if err != nil {
		return err
	}

	if task == nil {
		return errs.ErrTaskNotFound
	}

	// delete task
	val, err := s.repo.DeleteTask(ctx, taskID, projectID, userId)
	if err != nil {
		return err
	}
	if !val {
		return errs.ErrTaskNotFound
	}

	return nil
}

func (s *TaskService) AssignTask(ctx context.Context, taskID, assignedTo, assignedBy, projectID string) error {
	assignedTo = strings.TrimSpace(assignedTo)
	if assignedTo == "" {
		return fmt.Errorf("%w: assigned_to is required", errs.ErrValidation)
	}

	ok, err := s.repo.AssignTask(ctx, taskID, assignedTo, assignedBy, projectID)
	if err != nil {
		return err
	}
	if !ok {
		return errs.ErrTaskNotFound
	}
	return nil
}

func (s *TaskService) UnAssignTask(ctx context.Context, taskID, assignedBy, projectID string) error {
	ok, err := s.repo.UnAssignTask(ctx, taskID, assignedBy, projectID)
	if err != nil {
		return err
	}
	if !ok {
		return errs.ErrTaskNotFound
	}
	return nil
}

func (s *TaskService) ChangeStatus(ctx context.Context, taskID, status, updatedBy, projectID string) error {
	status = strings.TrimSpace(status)
	if !slices.Contains([]string{dtos.StatusTodo, dtos.StatusInProgress, dtos.StatusDone}, status) {
		return fmt.Errorf("%w: status must be todo, in_progress, or done", errs.ErrValidation)
	}

	ok, err := s.repo.ChangeStatus(ctx, taskID, status, updatedBy, projectID)
	if err != nil {
		return err
	}
	if !ok {
		return errs.ErrTaskNotFound
	}
	return nil
}
