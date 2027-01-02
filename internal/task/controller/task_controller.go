package controller

import (
	"errors"
	"go-project-management/internal/shared/errs"
	"go-project-management/internal/task/dtos"
	"go-project-management/internal/task/service"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TaskController struct {
	taskService *service.TaskService
}

type assignTaskRequest struct {
	AssignedTo string `json:"assigned_to" binding:"required"`
}

type changeTaskStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func NewTaskController(taskService *service.TaskService) *TaskController {
	return &TaskController{
		taskService: taskService,
	}
}

func (c *TaskController) CreateTask(ctx *gin.Context) {
	userID, ok := extractUserID(ctx)
	if !ok {
		return
	}

	projectID := ctx.Param("id")
	if projectID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "project id is required"})
		return
	}

	var taskDTO dtos.CreateTaskDTO
	if err := ctx.ShouldBindJSON(&taskDTO); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
		return
	}

	res, err := c.taskService.CreateTask(ctx.Request.Context(), &taskDTO, userID, projectID)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, res)
}

func (c *TaskController) ListTasks(ctx *gin.Context) {
	if _, ok := extractUserID(ctx); !ok {
		return
	}

	projectID := ctx.Param("id")
	if projectID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "project id is required"})
		return
	}

	res, err := c.taskService.ListTasks(ctx.Request.Context(), projectID, &dtos.ListTaskDTO{})
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, res)
}

func (c *TaskController) GetTaskByID(ctx *gin.Context) {
	if _, ok := extractUserID(ctx); !ok {
		return
	}

	projectID := ctx.Param("id")
	taskID := ctx.Param("taskId")
	if projectID == "" || taskID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "project id and task id are required"})
		return
	}

	res, err := c.taskService.GetTaskByID(ctx.Request.Context(), taskID, projectID)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, res)
}

func (c *TaskController) UpdateTask(ctx *gin.Context) {
	if _, ok := extractUserID(ctx); !ok {
		return
	}

	projectID := ctx.Param("id")
	taskID := ctx.Param("taskId")
	if projectID == "" || taskID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "project id and task id are required"})
		return
	}

	var taskDTO dtos.UpdateTaskDTO
	if err := ctx.ShouldBindJSON(&taskDTO); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
		return
	}
	if taskDTO.ProjectID == "" {
		taskDTO.ProjectID = projectID
	}

	res, err := c.taskService.UpdateTask(ctx.Request.Context(), &taskDTO, taskID, projectID)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, res)
}

func (c *TaskController) DeleteTask(ctx *gin.Context) {
	userID, ok := extractUserID(ctx)
	if !ok {
		return
	}

	projectID := ctx.Param("id")
	taskID := ctx.Param("taskId")
	if projectID == "" || taskID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "project id and task id are required"})
		return
	}

	if err := c.taskService.DeleteTask(ctx.Request.Context(), taskID, projectID, userID); err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "task deleted successfully"})
}

func (c *TaskController) AssignTask(ctx *gin.Context) {
	userID, ok := extractUserID(ctx)
	if !ok {
		return
	}

	projectID := ctx.Param("id")
	taskID := ctx.Param("taskId")
	if projectID == "" || taskID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "project id and task id are required"})
		return
	}

	var req assignTaskRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "assigned_to is required"})
		return
	}

	if err := c.taskService.AssignTask(ctx.Request.Context(), taskID, req.AssignedTo, userID, projectID); err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "task assigned successfully"})
}

func (c *TaskController) UnAssignTask(ctx *gin.Context) {
	userID, ok := extractUserID(ctx)
	if !ok {
		return
	}

	projectID := ctx.Param("id")
	taskID := ctx.Param("taskId")
	if projectID == "" || taskID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "project id and task id are required"})
		return
	}

	if err := c.taskService.UnAssignTask(ctx.Request.Context(), taskID, userID, projectID); err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "task unassigned successfully"})
}

func (c *TaskController) ChangeStatus(ctx *gin.Context) {
	userID, ok := extractUserID(ctx)
	if !ok {
		return
	}

	projectID := ctx.Param("id")
	taskID := ctx.Param("taskId")
	if projectID == "" || taskID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "project id and task id are required"})
		return
	}

	var req changeTaskStatusRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "status is required"})
		return
	}

	if err := c.taskService.ChangeStatus(ctx.Request.Context(), taskID, req.Status, userID, projectID); err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "task status updated successfully"})
}

func extractUserID(ctx *gin.Context) (string, bool) {
	userID := ctx.GetString("user_id")
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return "", false
	}
	return userID, true
}

func writeServiceError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, errs.ErrValidation):
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
	case errors.Is(err, errs.ErrTaskNotFound), errors.Is(err, errs.ErrProjectNotFound), errors.Is(err, errs.ErrUserNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
	default:
		log.Printf("task controller error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
	}
}
