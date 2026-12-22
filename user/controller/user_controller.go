package controller

import (
	user_dtos "go-project-management/user/dtos"
	"go-project-management/user/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService *service.UserService
}

func NewUserController(userService *service.UserService) *UserController {
	return &UserController{userService: userService}
}

func (c *UserController) Register(ctx *gin.Context) {
	var req user_dtos.UserCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	res, err := c.userService.CreateUser(&req)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "User already exists" {
			status = http.StatusConflict
		}
		ctx.JSON(status, gin.H{"message": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, res)
}

func (c *UserController) Login(ctx *gin.Context) {
	var req user_dtos.UserLoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	res, err := c.userService.LoginUser(&req)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "invalid email or password" {
			status = http.StatusUnauthorized
		}
		ctx.JSON(status, gin.H{"message": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, res)
}
