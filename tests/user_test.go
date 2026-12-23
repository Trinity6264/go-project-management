package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	httpserver "go-project-management/internal/platform/http"
	user_dtos "go-project-management/internal/user/dtos"

	"github.com/gin-gonic/gin"
)

func TestUserRegisterAndLoginEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("JWT_SECRET", "test-secret-key")

	router := httpserver.NewRouter()

	// 1. Register valid user
	registerBody := `{"email":"test@example.com","password":"secret123","name":"Alex"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users/register", bytes.NewBufferString(registerBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", rec.Code, rec.Body.String())
	}

	var registerResp user_dtos.UserLoginResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &registerResp); err != nil {
		t.Fatalf("failed to decode register response: %v", err)
	}
	if registerResp.Token == "" || registerResp.Email != "test@example.com" {
		t.Fatalf("unexpected register response: %+v", registerResp)
	}

	// 2. Duplicate registration returns 409 Conflict
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users/register", bytes.NewBufferString(registerBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict, got %d: %s", rec.Code, rec.Body.String())
	}

	// 3. Invalid registration payload returns 400 Bad Request
	badBody := `{"email":"bad","password":"12","name":"A"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users/register", bytes.NewBufferString(badBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request, got %d: %s", rec.Code, rec.Body.String())
	}

	// 4. Login with valid credentials returns 200 OK
	loginBody := `{"email":"test@example.com","password":"secret123"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users/login", bytes.NewBufferString(loginBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}

	// 5. Login with wrong password returns 401 Unauthorized
	wrongLoginBody := `{"email":"test@example.com","password":"wrong"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users/login", bytes.NewBufferString(wrongLoginBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d: %s", rec.Code, rec.Body.String())
	}
}
