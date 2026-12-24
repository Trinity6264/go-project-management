package controller

import (
	"errors"
	user_dtos "go-project-management/internal/user/dtos"
	"go-project-management/internal/user/errs"
	"go-project-management/internal/user/service"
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

	res, err := c.userService.CreateUser(ctx, &req)
	if err != nil {
		writeServiceError(ctx, err)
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

	res, err := c.userService.LoginUser(ctx, &req)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, res)
}

func (c *UserController) GetUserProfile(ctx *gin.Context) {

	// extract user id from jwt token
	userId := ctx.MustGet("user_id").(string)

	if userId == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "UnAuthorized to access this resource"})
		return
	}

	id := ctx.Param("id")

	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "user id is required"})
		return
	}

	res, err := c.userService.FindUserById(ctx, id)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, res)
}

// email
func (c *UserController) GetUserByEmail(ctx *gin.Context) {
	// extract user id from jwt token
	userId := ctx.MustGet("user_id").(string)

	if userId == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "UnAuthorized to access this resource"})
		return
	}
	email := ctx.Query("email")

	if email == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "user email is required"})
		return
	}

	res, err := c.userService.FindUserByEmail(ctx, email)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, res)
}

// delete
func (c *UserController) DeleteUser(ctx *gin.Context) {
	// extract user id from jwt token
	userId := ctx.MustGet("user_id").(string)

	if userId == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "UnAuthorized to access this resource"})
		return
	}

	err := c.userService.DeleteUser(ctx, userId)
	if err != nil {
		writeServiceError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "user deleted successfully"})
}

func writeServiceError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, errs.ErrValidation):
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
	case errors.Is(err, errs.ErrUserAlreadyExists):
		ctx.JSON(http.StatusConflict, gin.H{"message": err.Error()})
	case errors.Is(err, errs.ErrInvalidCredentials):
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
	case errors.Is(err, errs.ErrUserNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
	}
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
