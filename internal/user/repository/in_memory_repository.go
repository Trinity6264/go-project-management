package repository

import (
	"context"
	"go-project-management/internal/shared/errs"
	model "go-project-management/internal/user/model"
	"sync"
)

type InMemoryRepository struct {
	users []model.User
	mu    sync.RWMutex
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		users: make([]model.User, 0),
		mu:    sync.RWMutex{},
	}
}

func (r *InMemoryRepository) FindUserById(_ context.Context, id string) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, user := range r.users {
		if user.ID == id {
			return &user, nil
		}
	}
	return nil, errs.ErrUserNotFound
}

func (r *InMemoryRepository) FindUserByEmail(_ context.Context, email string) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, user := range r.users {
		if user.Email == email {
			return &user, nil
		}
	}
	return nil, errs.ErrUserNotFound
}

func (r *InMemoryRepository) CreateUser(_ context.Context, user *model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existingUser := range r.users {
		if existingUser.Email == user.Email {
			return errs.ErrUserAlreadyExists
		}
	}

	r.users = append(r.users, *user)
	return nil
}

func (r *InMemoryRepository) DeleteUser(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, user := range r.users {
		if user.ID == id {
			r.users = append(r.users[:i], r.users[i+1:]...)
			return nil
		}
	}
	return errs.ErrUserNotFound
}
