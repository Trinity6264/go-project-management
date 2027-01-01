package controller

import (
	"errors"
	"go-project-management/internal/shared/errs"
	"go-project-management/internal/task/dtos"
	"go-project-management/internal/task/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TaskController struct {
	taskService *service.TaskService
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
	if taskDTO.ProjectID == "" {
		taskDTO.ProjectID = projectID
	}

	res, err := c.taskService.CreateTask(ctx.Request.Context(), &taskDTO, userID)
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
	case errors.Is(err, errs.ErrTaskNotFound), errors.Is(err, errs.ErrProjectNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
	}
}
