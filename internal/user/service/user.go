package service

import (
	"context"
	"errors"
	"go-project-management/internal/auth"
	"go-project-management/internal/shared"
	"go-project-management/internal/shared/errs"
	user_dtos "go-project-management/internal/user/dtos"
	userInterface "go-project-management/internal/user/interface"
	"go-project-management/internal/user/model"
	"strings"
	"time"
)

type UserService struct {
	userInterface userInterface.UserRepositoryInterface
	jwtSecret     string
}

func NewUserService(userInterface userInterface.UserRepositoryInterface, jwtSecret string) *UserService {
	return &UserService{userInterface: userInterface, jwtSecret: jwtSecret}
}

func (u *UserService) CreateUser(ctx context.Context, user *user_dtos.UserCreateRequest) (*user_dtos.UserLoginResponse, error) {
	// Input validation

	if err := user.Validate(); err != nil {
		return nil, err
	}

	// Hash password
	hashedPassword, err := auth.HashedPassword(user.Password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}
	now := time.Now()

	newUid, err := shared.GenerateNewUID()
	if err != nil {
		return nil, err
	}

	userModel := model.User{
		ID:             newUid,
		Email:          user.Email,
		Name:           user.Name,
		HashedPassword: hashedPassword,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// Call repository
	erre := u.userInterface.CreateUser(ctx, &userModel)
	if erre != nil {
		return nil, erre
	}

	// Generate JWT
	token, err := auth.GenerateJWT(userModel.ID, userModel.Email, u.jwtSecret)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	userLoginResponse := user_dtos.UserLoginResponse{
		Email:     userModel.Email,
		Id:        userModel.ID,
		Name:      userModel.Name,
		CreatedAt: userModel.CreatedAt,
		UpdatedAt: userModel.UpdatedAt,
		Token:     token,
	}

	return &userLoginResponse, nil
}

func (u *UserService) LoginUser(ctx context.Context, req *user_dtos.UserLoginRequest) (*user_dtos.UserLoginResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	existingUser, err := u.userInterface.FindUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, errs.ErrUserNotFound) {
			return nil, errs.ErrInvalidCredentials
		}
		return nil, err
	}

	if err := auth.ComparePassword(req.Password, existingUser.HashedPassword); err != nil {
		return nil, errs.ErrInvalidCredentials
	}

	token, err := auth.GenerateJWT(existingUser.ID, existingUser.Email, u.jwtSecret)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &user_dtos.UserLoginResponse{
		Id:        existingUser.ID,
		Email:     existingUser.Email,
		Name:      existingUser.Name,
		Token:     token,
		CreatedAt: existingUser.CreatedAt,
		UpdatedAt: existingUser.UpdatedAt,
	}, nil
}

func (u *UserService) FindUserById(ctx context.Context, id string) (*user_dtos.UserResponse, error) {
	data, err := u.userInterface.FindUserById(ctx, id)
	if err != nil {
		return nil, err
	}
	return &user_dtos.UserResponse{
		Id:        data.ID,
		Email:     data.Email,
		Name:      data.Name,
		CreatedAt: data.CreatedAt,
		UpdatedAt: data.UpdatedAt,
	}, nil
}

func (u *UserService) FindUserByEmail(ctx context.Context, email string) (*user_dtos.UserResponse, error) {
	data, err := u.userInterface.FindUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return nil, err
	}
	return &user_dtos.UserResponse{
		Id:        data.ID,
		Email:     data.Email,
		Name:      data.Name,
		CreatedAt: data.CreatedAt,
		UpdatedAt: data.UpdatedAt,
	}, nil
}

func (u *UserService) DeleteUser(ctx context.Context, id string) error {
	return u.userInterface.DeleteUser(ctx, id)
}
