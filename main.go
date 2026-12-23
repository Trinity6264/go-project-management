package main

import (
	"fmt"
	"go-project-management/user/controller"
	"go-project-management/user/repository"
	"go-project-management/user/service"
	"net/http"
	"os"

	"github.com/danielkov/gin-helmet/ginhelmet"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		panic("Failed to load environment variables: " + err.Error())
	}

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

	port := os.Getenv("PORT")

	fmt.Printf(":%s", port)

	if err := router.Run(":" + port); err != nil {
		panic(err)
	}
}
