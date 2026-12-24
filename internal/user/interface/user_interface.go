package userInterface

import (
	model "go-project-management/internal/user/model"
)

type UserRepositoryInterface interface {
	FindUserById(id string) (*model.User, error)

	FindUserByEmail(email string) (*model.User, error)

	CreateUser(user *model.User) (*model.User, error)

	// UpdateUser(user *user_dtos.UserCreateRequest) (*model.UserModel, error)

	DeleteUser(id string) error
}
