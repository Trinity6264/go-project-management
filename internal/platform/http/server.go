package httpserver

import (
	"go-project-management/internal/auth"
	"go-project-management/internal/user/controller"
	userInterface "go-project-management/internal/user/interface"
	"go-project-management/internal/user/service"
	"net/http"

	"github.com/danielkov/gin-helmet/ginhelmet"
	"github.com/gin-gonic/gin"
)

// NewRouter builds and configures the Gin HTTP router.
func NewRouter(userRepo userInterface.UserRepositoryInterface) *gin.Engine {
	router := gin.Default()
	router.Use(ginhelmet.Default())

	userService := service.NewUserService(userRepo)
	userController := controller.NewUserController(userService)

	userGroup := router.Group("/api/v1/users")
	{
		userGroup.POST("/register", userController.Register)
		userGroup.POST("/login", userController.Login)

		// protected routes
		userGroup.Use(auth.AuthRequired())
		userGroup.GET("/:id", userController.GetUserProfile)
		userGroup.GET("/", userController.GetUserByEmail)
		userGroup.DELETE("/", userController.DeleteUser)
	}

	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "ok",
		})
	})

	return router
}
