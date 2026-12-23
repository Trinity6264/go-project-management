package userInterface

import (
	model "go-project-management/internal/user/model"
)

type UserRepositoryInterface interface {
	FindUserById(id string) (*model.UserModel, error)

	FindUserByEmail(email string) (*model.UserModel, error)

	CreateUser(user *model.UserModel) (*model.UserModel, error)

	// UpdateUser(user *user_dtos.UserCreateRequest) (*model.UserModel, error)

	DeleteUser(id string) error
}
