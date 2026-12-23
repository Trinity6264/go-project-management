package service

import (
	"errors"
	user_dtos "go-project-management/internal/user/dtos"
	"go-project-management/internal/user/errs"
	"go-project-management/internal/user/repository"
	"testing"
)

func TestUserService_CreateAndLogin(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-key")
	svc := NewUserService(repository.NewInMemoryRepository())

	// Invalid request
	if _, err := svc.CreateUser(&user_dtos.UserCreateRequest{
		Email:    "not-an-email",
		Password: "secret",
		Name:     "Alex",
	}); !errors.Is(err, errs.ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}

	// Valid registration
	created, err := svc.CreateUser(&user_dtos.UserCreateRequest{
		Email:    "  Alex@Example.com ",
		Password: "secret123",
		Name:     " Alex ",
	})
	if err != nil {
		t.Fatalf("expected no error creating user, got %v", err)
	}
	if created.Email != "alex@example.com" || created.Name != "Alex" {
		t.Fatalf("expected normalized email/name, got %+v", created)
	}
	if created.Token == "" {
		t.Fatal("expected JWT token to be returned")
	}

	// Duplicate email
	if _, err := svc.CreateUser(&user_dtos.UserCreateRequest{
		Email:    "alex@example.com",
		Password: "secret123",
		Name:     "Alex",
	}); !errors.Is(err, errs.ErrUserAlreadyExists) {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}

	// Login with valid credentials (case-insensitive email)
	loggedIn, err := svc.LoginUser(&user_dtos.UserLoginRequest{
		Email:    "ALEX@example.com",
		Password: "secret123",
	})
	if err != nil {
		t.Fatalf("expected login to succeed, got %v", err)
	}
	if loggedIn.Token == "" || loggedIn.Id != created.Id {
		t.Fatalf("unexpected login response: %+v", loggedIn)
	}

	// Login with wrong password
	if _, err := svc.LoginUser(&user_dtos.UserLoginRequest{
		Email:    "alex@example.com",
		Password: "wrongpassword",
	}); !errors.Is(err, errs.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	// Login with unknown email
	if _, err := svc.LoginUser(&user_dtos.UserLoginRequest{
		Email:    "nobody@example.com",
		Password: "secret123",
	}); !errors.Is(err, errs.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	// FindUserByEmail normalizes input
	found, err := svc.FindUserByEmail("  ALEX@example.com ")
	if err != nil || found.Id != created.Id {
		t.Fatalf("expected FindUserByEmail to find user, got %+v, err=%v", found, err)
	}
}
