package service

import (
	"errors"
	user_dtos "go-project-management/user/dtos"
	"go-project-management/user/errs"
	userInterface "go-project-management/user/interface"
	"go-project-management/user/model"
	"go-project-management/utils"
	"strings"
	"time"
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
	now := time.Now()

	newUid, err := utils.GenerateNewUID()
	if err != nil {
		return nil, err
	}

	userModel := model.UserModel{
		Id:             newUid,
		Email:          user.Email,
		Name:           user.Name,
		HashedPassword: hashedPassword,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// Call repository
	data, err := u.userInterface.CreateUser(&userModel)
	if err != nil {
		return nil, err
	}

	// Generate JWT
	token, err := utils.GenerateJWT(data.Id, data.Email)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	userLoginResponse := user_dtos.UserLoginResponse{
		Email:     data.Email,
		Id:        data.Id,
		Name:      data.Name,
		CreatedAt: data.CreatedAt,
		UpdatedAt: data.UpdatedAt,
		Token:     token,
	}

	return &userLoginResponse, nil
}

func (u *UserService) LoginUser(req *user_dtos.UserLoginRequest) (*user_dtos.UserLoginResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	existingUser, err := u.userInterface.FindUserByEmail(req.Email)
	if err != nil {
		if errors.Is(err, errs.ErrUserNotFound) {
			return nil, errs.ErrInvalidCredentials
		}
		return nil, err
	}

	if err := utils.ComparePassword(req.Password, existingUser.HashedPassword); err != nil {
		return nil, errs.ErrInvalidCredentials
	}

	token, err := utils.GenerateJWT(existingUser.Id, existingUser.Email)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &user_dtos.UserLoginResponse{
		Id:        existingUser.Id,
		Email:     existingUser.Email,
		Name:      existingUser.Name,
		Token:     token,
		CreatedAt: existingUser.CreatedAt,
		UpdatedAt: existingUser.UpdatedAt,
	}, nil
}

func (u *UserService) FindUserById(id string) (*user_dtos.UserResponse, error) {
	data, err := u.userInterface.FindUserById(id)
	if err != nil {
		return nil, err
	}
	return &user_dtos.UserResponse{
		Id:        data.Id,
		Email:     data.Email,
		Name:      data.Name,
		CreatedAt: data.CreatedAt,
		UpdatedAt: data.UpdatedAt,
	}, nil
}

func (u *UserService) FindUserByEmail(email string) (*user_dtos.UserResponse, error) {
	data, err := u.userInterface.FindUserByEmail(strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return nil, err
	}
	return &user_dtos.UserResponse{
		Id:        data.Id,
		Email:     data.Email,
		Name:      data.Name,
		CreatedAt: data.CreatedAt,
		UpdatedAt: data.UpdatedAt,
	}, nil
}

func (u *UserService) DeleteUser(id string) error {
	return u.userInterface.DeleteUser(id)
}
