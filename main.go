package main

import (
	"go-project-management/user/controller"
	"go-project-management/user/repository"
	"go-project-management/user/service"
	"net/http"

	"github.com/danielkov/gin-helmet/ginhelmet"
	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()

	// helmet middleware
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

	if err := router.Run(); err != nil {
		panic(err)
	}
}
