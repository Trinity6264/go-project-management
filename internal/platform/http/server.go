package httpserver

import (
	"go-project-management/internal/auth"
	projectControllerPkg "go-project-management/internal/project/controller"
	projectInterfaces "go-project-management/internal/project/interfaces"
	projectServicePkg "go-project-management/internal/project/service"
	taskControllerPkg "go-project-management/internal/task/controller"
	taskInterfaces "go-project-management/internal/task/interfaces"
	taskServicePkg "go-project-management/internal/task/service"
	"go-project-management/internal/user/controller"
	userInterface "go-project-management/internal/user/interface"
	"go-project-management/internal/user/service"
	"net/http"

	"github.com/danielkov/gin-helmet/ginhelmet"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewRouter builds and configures the Gin HTTP router.
func NewRouter(
	userRepo userInterface.UserRepositoryInterface,
	projectRepo projectInterfaces.Project,
	taskRepo taskInterfaces.TaskRepository,
	pool *pgxpool.Pool,
	jwtSecret string,
) *gin.Engine {
	router := gin.Default()
	router.Use(ginhelmet.Default())

	userService := service.NewUserService(userRepo, jwtSecret)
	userController := controller.NewUserController(userService)

	userGroup := router.Group("/api/v1/users")
	{
		userGroup.POST("/register", userController.Register)
		userGroup.POST("/login", userController.Login)

		// protected routes
		userGroup.Use(auth.AuthRequired(jwtSecret))
		userGroup.GET("/me", userController.GetUserProfile)
		userGroup.DELETE("/me", userController.DeleteUser)
	}

	if projectRepo != nil || taskRepo != nil {
		projectGroup := router.Group("/api/v1/projects")
		projectGroup.Use(auth.AuthRequired(jwtSecret))
		{
			if projectRepo != nil {
				projectService := projectServicePkg.NewProjectService(projectRepo)
				projectController := projectControllerPkg.NewProjectController(projectService)

				projectGroup.POST("", projectController.CreateProject)
				projectGroup.GET("", projectController.GetAllProjects)
				projectGroup.GET("/:id", projectController.GetProjectByID)
				projectGroup.PUT("/:id", projectController.UpdateProject)
				projectGroup.PATCH("/:id/status", projectController.UpdateProjectStatus)
				projectGroup.DELETE("/:id", projectController.DeleteProject)
			}

			if taskRepo != nil {
				taskService := taskServicePkg.NewTaskService(taskRepo)
				taskController := taskControllerPkg.NewTaskController(taskService)

				projectGroup.POST("/:id/tasks", taskController.CreateTask)
				projectGroup.GET("/:id/tasks", taskController.ListTasks)
				projectGroup.GET("/:id/tasks/:taskId", taskController.GetTaskByID)
				projectGroup.PUT("/:id/tasks/:taskId", taskController.UpdateTask)
				projectGroup.PATCH("/:id/tasks/:taskId/assign", taskController.AssignTask)
				projectGroup.PATCH("/:id/tasks/:taskId/unassign", taskController.UnAssignTask)
				projectGroup.PATCH("/:id/tasks/:taskId/status", taskController.ChangeStatus)
				projectGroup.DELETE("/:id/tasks/:taskId", taskController.DeleteTask)
			}
		}
	}

	router.GET("/health", func(ctx *gin.Context) {
		if pool != nil {
			if err := pool.Ping(ctx); err != nil {
				ctx.JSON(http.StatusServiceUnavailable, gin.H{
					"message": "db is not running",
				})
				return
			}
		}
		ctx.JSON(http.StatusOK, gin.H{
			"message": "ok",
		})
	})

	return router
}
