package userInterface

import (
	"context"
	model "go-project-management/internal/user/model"
)

type UserRepositoryInterface interface {
	FindUserById(ctx context.Context, id string) (*model.User, error)

	FindUserByEmail(ctx context.Context, email string) (*model.User, error)

	CreateUser(ctx context.Context, user *model.User) error

	// UpdateUser(user *user_dtos.UserCreateRequest) (*model.UserModel, error)

	DeleteUser(ctx context.Context, id string) error
}
