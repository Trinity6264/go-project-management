package repository

import (
	"context"
	"errors"
	"fmt"
	"go-project-management/internal/shared/errs"
	"go-project-management/internal/user/model"
	"sync"
	"testing"
	"time"
)

func TestInMemoryRepository_CRUD(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryRepository()
	now := time.Now()
	user := &model.User{
		ID:             "u-1",
		Email:          "alex@example.com",
		Name:           "Alex",
		HashedPassword: "hashed-password",
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := repo.CreateUser(ctx, user); err != nil {
		t.Fatalf("expected no error creating user, got %v", err)
	}

	// Duplicate email should return ErrUserAlreadyExists
	if err := repo.CreateUser(ctx, user); !errors.Is(err, errs.ErrUserAlreadyExists) {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}

	// Find by ID and email
	byID, err := repo.FindUserById(ctx, "u-1")
	if err != nil || byID.Email != "alex@example.com" {
		t.Fatalf("expected to find user by ID, got %+v, err=%v", byID, err)
	}
	byEmail, err := repo.FindUserByEmail(ctx, "alex@example.com")
	if err != nil || byEmail.ID != "u-1" {
		t.Fatalf("expected to find user by email, got %+v, err=%v", byEmail, err)
	}

	// Delete user and verify not found
	if err := repo.DeleteUser(ctx, "u-1"); err != nil {
		t.Fatalf("expected no error deleting user, got %v", err)
	}
	if _, err := repo.FindUserById(ctx, "u-1"); !errors.Is(err, errs.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound after delete, got %v", err)
	}
	if err := repo.DeleteUser(ctx, "u-1"); !errors.Is(err, errs.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound deleting missing user, got %v", err)
	}
}

func TestInMemoryRepository_ConcurrentAccess(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryRepository()
	var wg sync.WaitGroup

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			now := time.Now()
			u := &model.User{
				ID:        fmt.Sprintf("id-%d", n),
				Email:     fmt.Sprintf("user%d@example.com", n),
				Name:      "User",
				CreatedAt: now,
				UpdatedAt: now,
			}
			if err := repo.CreateUser(ctx, u); err != nil {
				t.Errorf("unexpected error creating user %d: %v", n, err)
			}
			if _, err := repo.FindUserByEmail(ctx, u.Email); err != nil {
				t.Errorf("unexpected error finding user %d: %v", n, err)
			}
		}(i)
	}

	wg.Wait()
}
