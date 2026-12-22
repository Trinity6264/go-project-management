package userInterface

import (
	user_dtos "go-project-management/user/dtos"
	model "go-project-management/user/model"
)

type UserRepositoryInterface interface {
	FindUserById(id string) (*model.UserModel, error)

	FindUserByEmail(email string) (*model.UserModel, error)

	LoginUser(user *user_dtos.UserLoginRequest) (*model.UserModel, error)

	CreateUser(user *user_dtos.UserCreateRequest) (*model.UserModel, error)

	// UpdateUser(user *user_dtos.UserCreateRequest) (*model.UserModel, error)

	DeleteUser(id string) error
}
