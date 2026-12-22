package user_repository

import (
	"errors"
	user_dtos "go-project-management/user/dtos"
	model "go-project-management/user/model"
	"go-project-management/utils"
	"sync"
	"time"
)

type InMemoryRepository struct {
	users []model.UserModel
	vu    sync.Mutex
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		users: make([]model.UserModel, 0),
		vu:    sync.Mutex{},
	}
}

func (r *InMemoryRepository) FindUserById(id string) (*model.UserModel, error) {
	r.vu.Lock()
	defer r.vu.Unlock()
	for _, user := range r.users {
		if user.Id == id {
			return &user, nil
		}
	}
	return nil, errors.New("User not found")
}

func (r *InMemoryRepository) FindUserByEmail(email string) (*model.UserModel, error) {
	r.vu.Lock()
	defer r.vu.Unlock()
	for _, user := range r.users {
		if user.Email == email {
			return &user, nil
		}
	}
	return nil, errors.New("User not found")
}

func (r *InMemoryRepository) LoginUser(user *user_dtos.UserLoginRequest) (*model.UserModel, error) {
	r.vu.Lock()
	defer r.vu.Unlock()
	for _, existingUser := range r.users {
		if existingUser.Email == user.Email {
			if existingUser.Password != user.Password {
				return nil, errors.New("Invalid password")
			}
			return &existingUser, nil
		}
	}
	return nil, errors.New("User not found")
}

func (r *InMemoryRepository) CreateUser(user *user_dtos.UserCreateRequest) (*model.UserModel, error) {
	r.vu.Lock()
	defer r.vu.Unlock()
	now := time.Now()
	for _, existingUser := range r.users {
		if existingUser.Email == user.Email {
			return nil, errors.New("User already exists")
		}
	}
	newUid, err := utils.GenerateNewUID()
	if err != nil {
		return nil, err
	}
	userResponse := model.UserModel{
		Id:        newUid,
		Email:     user.Email,
		Name:      user.Name,
		Password:  user.Password,
		CreatedAt: now,
		UpdatedAt: now,
	}
	r.users = append(r.users, userResponse)
	return &userResponse, nil
}

func (r *InMemoryRepository) DeleteUser(id string) error {
	r.vu.Lock()
	defer r.vu.Unlock()
	for i, user := range r.users {
		if user.Id == id {
			r.users = append(r.users[:i], r.users[i+1:]...)
			return nil
		}
	}
	return errors.New("User not found")
}
