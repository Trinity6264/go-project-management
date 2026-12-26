package controller

import (
	"errors"
	"go-project-management/internal/project/dtos"
	"go-project-management/internal/project/service"
	"go-project-management/internal/shared/errs"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProjectController struct {
	projectService *service.ProjectService
}

func NewProjectController(projectService *service.ProjectService) *ProjectController {
	return &ProjectController{projectService: projectService}
}

type updateProjectStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func (c *ProjectController) CreateProject(ctx *gin.Context) {
	userID, ok := extractUserID(ctx)
	if !ok {
		return
	}

	var req dtos.CreateProjectRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "title is required"})
		return
	}

	res, err := c.projectService.CreateProject(ctx.Request.Context(), &req, userID)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, res)
}

func (c *ProjectController) GetAllProjects(ctx *gin.Context) {
	userID, ok := extractUserID(ctx)
	if !ok {
		return
	}

	res, err := c.projectService.GetAllProjects(ctx.Request.Context(), userID)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, res)
}

func (c *ProjectController) GetProjectByID(ctx *gin.Context) {
	userID, ok := extractUserID(ctx)
	if !ok {
		return
	}

	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "project id is required"})
		return
	}

	res, err := c.projectService.GetProjectByID(ctx.Request.Context(), id, userID)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, res)
}

func (c *ProjectController) UpdateProject(ctx *gin.Context) {
	userID, ok := extractUserID(ctx)
	if !ok {
		return
	}

	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "project id is required"})
		return
	}

	var req dtos.CreateProjectRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "title is required"})
		return
	}

	res, err := c.projectService.UpdateProject(ctx.Request.Context(), id, &req, userID)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, res)
}

func (c *ProjectController) UpdateProjectStatus(ctx *gin.Context) {
	userID, ok := extractUserID(ctx)
	if !ok {
		return
	}

	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "project id is required"})
		return
	}

	var req updateProjectStatusRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "status is required"})
		return
	}

	res, err := c.projectService.UpdateProjectStatus(ctx.Request.Context(), id, req.Status, userID)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, res)
}

func (c *ProjectController) DeleteProject(ctx *gin.Context) {
	userID, ok := extractUserID(ctx)
	if !ok {
		return
	}

	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "project id is required"})
		return
	}

	if err := c.projectService.DeleteProject(ctx.Request.Context(), id, userID); err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "project deleted successfully"})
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
	case errors.Is(err, errs.ErrProjectNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
	}
}
