package repository

import (
	"go-project-management/internal/user/errs"
	model "go-project-management/internal/user/model"
	"sync"
)

type InMemoryRepository struct {
	users []model.UserModel
	mu    sync.RWMutex
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		users: make([]model.UserModel, 0),
		mu:    sync.RWMutex{},
	}
}

func (r *InMemoryRepository) FindUserById(id string) (*model.UserModel, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, user := range r.users {
		if user.Id == id {
			return &user, nil
		}
	}
	return nil, errs.ErrUserNotFound
}

func (r *InMemoryRepository) FindUserByEmail(email string) (*model.UserModel, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, user := range r.users {
		if user.Email == email {
			return &user, nil
		}
	}
	return nil, errs.ErrUserNotFound
}

func (r *InMemoryRepository) CreateUser(user *model.UserModel) (*model.UserModel, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existingUser := range r.users {
		if existingUser.Email == user.Email {
			return nil, errs.ErrUserAlreadyExists
		}
	}

	r.users = append(r.users, *user)
	return user, nil
}

func (r *InMemoryRepository) DeleteUser(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, user := range r.users {
		if user.Id == id {
			r.users = append(r.users[:i], r.users[i+1:]...)
			return nil
		}
	}
	return errs.ErrUserNotFound
}
