package main

import (
	"errors"
	"net/http"

	"github.com/danielkov/gin-helmet/ginhelmet"
	"github.com/gin-gonic/gin"
)

func GetHealth(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "ok",
		"status":  "playing",
	})
}

func GetName(ctx *gin.Context) {
	name := ctx.Param("name")
	ctx.JSON(http.StatusOK, gin.H{
		"message": "ok",
		"name":    name,
	})
}

func AuthRequired() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authorizationHeader := ctx.GetHeader("Authorization")
		if authorizationHeader == "" {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"message": "unauthorized",
			})
			return
		}
	}
}

func Paginated(ctx *gin.Context) {
	// limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	// if err != nil {
	// 	ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
	// 		"message": "Limit is not valid integer",
	// 	})
	// 	return
	// }

	// offset, _ := strconv.Atoi(ctx.DefaultQuery("offset", "10"))

	// ctx.JSON(http.StatusOK, gin.H{
	// 	"message": "ok",
	// 	"limit":   limit,
	// 	"offset":  offset,
	// })
	ctx.Error(errors.New("Something went wrong"))
}

func ErrorHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()

		if len(ctx.Errors) > 0 {
			err := ctx.Errors[0]
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": err.Error(),
				"status":  http.StatusInternalServerError,
			})
		}
	}
}

func main() {
	server := gin.Default()
	server.Use(ginhelmet.Default())

	server.Use(ErrorHandler())

	v1 := server.Group("/api/v1")
	v1.Use(AuthRequired())

	v1.GET("/health", GetHealth)
	v1.GET("/hello/:name", GetName)
	v1.GET("/paginated", Paginated)

	server.Run()
}
