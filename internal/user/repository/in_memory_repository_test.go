package repository

import (
	"errors"
	"fmt"
	"go-project-management/internal/user/errs"
	"go-project-management/internal/user/model"
	"sync"
	"testing"
	"time"
)

func TestInMemoryRepository_CRUD(t *testing.T) {
	repo := NewInMemoryRepository()
	now := time.Now()
	user := &model.UserModel{
		Id:             "u-1",
		Email:          "alex@example.com",
		Name:           "Alex",
		HashedPassword: "hashed-password",
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	created, err := repo.CreateUser(user)
	if err != nil {
		t.Fatalf("expected no error creating user, got %v", err)
	}
	if created.Id != "u-1" {
		t.Fatalf("expected Id u-1, got %s", created.Id)
	}

	// Duplicate email should return ErrUserAlreadyExists
	if _, err := repo.CreateUser(user); !errors.Is(err, errs.ErrUserAlreadyExists) {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}

	// Find by ID and email
	byID, err := repo.FindUserById("u-1")
	if err != nil || byID.Email != "alex@example.com" {
		t.Fatalf("expected to find user by ID, got %+v, err=%v", byID, err)
	}
	byEmail, err := repo.FindUserByEmail("alex@example.com")
	if err != nil || byEmail.Id != "u-1" {
		t.Fatalf("expected to find user by email, got %+v, err=%v", byEmail, err)
	}

	// Delete user and verify not found
	if err := repo.DeleteUser("u-1"); err != nil {
		t.Fatalf("expected no error deleting user, got %v", err)
	}
	if _, err := repo.FindUserById("u-1"); !errors.Is(err, errs.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound after delete, got %v", err)
	}
	if err := repo.DeleteUser("u-1"); !errors.Is(err, errs.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound deleting missing user, got %v", err)
	}
}

func TestInMemoryRepository_ConcurrentAccess(t *testing.T) {
	repo := NewInMemoryRepository()
	var wg sync.WaitGroup

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			now := time.Now()
			u := &model.UserModel{
				Id:        fmt.Sprintf("id-%d", n),
				Email:     fmt.Sprintf("user%d@example.com", n),
				Name:      "User",
				CreatedAt: now,
				UpdatedAt: now,
			}
			if _, err := repo.CreateUser(u); err != nil {
				t.Errorf("unexpected error creating user %d: %v", n, err)
			}
			if _, err := repo.FindUserByEmail(u.Email); err != nil {
				t.Errorf("unexpected error finding user %d: %v", n, err)
			}
		}(i)
	}

	wg.Wait()
}
