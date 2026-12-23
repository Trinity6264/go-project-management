package repository

import (
	"errors"
	model "go-project-management/user/model"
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
	return nil, errors.New("User not found")
}

func (r *InMemoryRepository) FindUserByEmail(email string) (*model.UserModel, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, user := range r.users {
		if user.Email == email {
			return &user, nil
		}
	}
	return nil, errors.New("User not found")
}

func (r *InMemoryRepository) CreateUser(user *model.UserModel) (*model.UserModel, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existingUser := range r.users {
		if existingUser.Email == user.Email {
			return nil, errors.New("User already exists")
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
	return errors.New("User not found")
}
