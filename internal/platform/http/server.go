package httpserver

import (
	"go-project-management/internal/user/controller"
	"go-project-management/internal/user/repository"
	"go-project-management/internal/user/service"
	"net/http"

	"github.com/danielkov/gin-helmet/ginhelmet"
	"github.com/gin-gonic/gin"
)

// NewRouter builds and configures the Gin HTTP router.
func NewRouter() *gin.Engine {
	router := gin.Default()
	router.Use(ginhelmet.Default())

	inMemoryRepo := repository.NewInMemoryRepository()
	userService := service.NewUserService(inMemoryRepo)
	userController := controller.NewUserController(userService)

	userGroup := router.Group("/api/v1/users")
	{
		userGroup.POST("/register", userController.Register)
		userGroup.POST("/login", userController.Login)
	}

	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "ok",
		})
	})

	return router
}
