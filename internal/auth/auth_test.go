package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHashedPasswordAndComparePassword(t *testing.T) {
	hash, err := HashedPassword("secret123")
	if err != nil {
		t.Fatalf("expected no error hashing password, got %v", err)
	}
	if hash == "secret123" {
		t.Fatal("expected hashed password to differ from plaintext")
	}

	if err := ComparePassword("secret123", hash); err != nil {
		t.Fatalf("expected matching password to succeed, got %v", err)
	}
	if err := ComparePassword("wrongpass", hash); err == nil {
		t.Fatal("expected mismatched password to fail")
	}
}

func TestGenerateAndVerifyJWT(t *testing.T) {
	const secret = "test-secret-key"

	if _, err := GenerateJWT("user-123", "alex@example.com", ""); err == nil {
		t.Fatal("expected empty secret to return error")
	}

	token, err := GenerateJWT("user-123", "alex@example.com", secret)
	if err != nil {
		t.Fatalf("expected no error generating JWT, got %v", err)
	}

	claims, err := VerifyJWT(token, secret)
	if err != nil {
		t.Fatalf("expected no error verifying JWT, got %v", err)
	}
	if claims.UserID != "user-123" || claims.Email != "alex@example.com" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	if _, err := VerifyJWT(token+"tampered", secret); err == nil {
		t.Fatal("expected tampered token to fail verification")
	}
}

func TestAuthRequiredMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "test-secret-key"

	token, err := GenerateJWT("user-123", "alex@example.com", secret)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	router := gin.New()
	router.GET("/protected", AuthRequired(secret), func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"user_id": ctx.GetString("user_id"),
			"email":   ctx.GetString("email"),
		})
	})

	tests := []struct {
		name       string
		authHeader string
		wantStatus int
	}{
		{name: "missing header", authHeader: "", wantStatus: http.StatusUnauthorized},
		{name: "non-bearer header", authHeader: "Basic abc", wantStatus: http.StatusUnauthorized},
		{name: "invalid token", authHeader: "Bearer invalid.token.here", wantStatus: http.StatusUnauthorized},
		{name: "valid token", authHeader: "Bearer " + token, wantStatus: http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d", tc.wantStatus, rec.Code)
			}
		})
	}
}
