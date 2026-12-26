package user_dtos

import (
	"fmt"
	"go-project-management/internal/shared/errs"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

type UserLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UserLoginResponse struct {
	Id        string    `json:"id"`
	Email     string    `json:"email"`
	Token     string    `json:"token"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserCreateRequest struct {
	Email    string `json:"email" binding:"required,email" msg:"email must be a valid email address"`
	Password string `json:"password" binding:"required,min=6,max=12" msg:"password must be between 6 and 12 characters"`
	Name     string `json:"name" binding:"required,min=3,max=20" msg:"name must be between 3 and 20 characters"`
}

type UserResponse struct {
	Id        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func normalizeAndValidateEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" {
		return "", fmt.Errorf("%w: email is required", errs.ErrValidation)
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(strings.SplitN(email, "@", 2)[1], ".") {
		return "", fmt.Errorf("%w: email is invalid", errs.ErrValidation)
	}
	return email, nil
}

// Validate normalizes and validates fields on UserLoginRequest.
func (u *UserLoginRequest) Validate() error {
	if u == nil {
		return fmt.Errorf("%w: request cannot be nil", errs.ErrValidation)
	}

	email, err := normalizeAndValidateEmail(u.Email)
	if err != nil {
		return err
	}
	u.Email = email

	if strings.TrimSpace(u.Password) == "" {
		return fmt.Errorf("%w: password is required", errs.ErrValidation)
	}

	return nil
}

// Validate normalizes and validates fields on UserCreateRequest.
func (u *UserCreateRequest) Validate() error {
	if u == nil {
		return fmt.Errorf("%w: request cannot be nil", errs.ErrValidation)
	}

	email, err := normalizeAndValidateEmail(u.Email)
	if err != nil {
		return err
	}
	u.Email = email

	u.Name = strings.TrimSpace(u.Name)
	nameLen := utf8.RuneCountInString(u.Name)
	if nameLen < 3 || nameLen > 20 {
		return fmt.Errorf("%w: name must be between 3 and 20 characters", errs.ErrValidation)
	}

	passLen := utf8.RuneCountInString(u.Password)
	if passLen < 6 || passLen > 12 {
		return fmt.Errorf("%w: password must be between 6 and 12 characters", errs.ErrValidation)
	}
	if strings.TrimSpace(u.Password) == "" {
		return fmt.Errorf("%w: password cannot be blank", errs.ErrValidation)
	}

	return nil
}
