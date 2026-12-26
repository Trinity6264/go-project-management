package httpserver

import (
	"go-project-management/internal/auth"
	"go-project-management/internal/user/controller"
	userInterface "go-project-management/internal/user/interface"
	"go-project-management/internal/user/service"
	"net/http"

	"github.com/danielkov/gin-helmet/ginhelmet"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewRouter builds and configures the Gin HTTP router.
func NewRouter(userRepo userInterface.UserRepositoryInterface, pool *pgxpool.Pool, jwtSecret string) *gin.Engine {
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

	router.GET("/health", func(ctx *gin.Context) {
		if pool == nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "db is not running",
			})
			return
		}
		if err := pool.Ping(ctx); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "db is not running",
			})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{
			"message": "ok",
		})
	})

	return router
}
