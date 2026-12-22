package service

import (
	"errors"
	user_dtos "go-project-management/user/dtos"
	userInterface "go-project-management/user/interface"
	"go-project-management/utils"
)

type UserService struct {
	userInterface userInterface.UserRepositoryInterface
}

func NewUserService(userInterface userInterface.UserRepositoryInterface) *UserService {
	return &UserService{userInterface: userInterface}
}

func (u *UserService) CreateUser(user *user_dtos.UserCreateRequest) (*user_dtos.UserLoginResponse, error) {
	// Input validation

	if err := user.Validate(); err != nil {
		return nil, err
	}
	
	// Hash password
	hashedPassword, err := utils.HashedPassword(user.Password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}
	user.Password = hashedPassword

	// Call repository
	data, err := u.userInterface.CreateUser(user)
	if err != nil {
		return nil, err
	}

	userLoginResponse := user_dtos.UserLoginResponse{
		Email:     data.Email,
		Id:        data.Id,
		Name:      data.Name,
		CreatedAt: data.CreatedAt,
		UpdatedAt: data.UpdatedAt,
		// Token: "",
	}

	return &userLoginResponse, nil
}
