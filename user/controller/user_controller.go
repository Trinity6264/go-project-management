package controller

import (
	"errors"
	user_dtos "go-project-management/user/dtos"
	"go-project-management/user/service"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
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
		ctx.JSON(http.StatusBadRequest, gin.H{"message": formatValidationError(&req, err)})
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
		ctx.JSON(http.StatusBadRequest, gin.H{"message": formatValidationError(&req, err)})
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

func formatValidationError(req any, err error) string {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) && len(ve) > 0 {
		fe := ve[0]
		t := reflect.TypeOf(req)
		if t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
		if t.Kind() == reflect.Struct {
			if field, ok := t.FieldByName(fe.StructField()); ok {
				if msg := field.Tag.Get("msg"); msg != "" {
					return msg
				}
			}
		}
		return strings.ToLower(fe.Field()) + " is invalid"
	}
	return "invalid request body"
}
