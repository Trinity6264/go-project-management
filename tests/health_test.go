package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	httpserver "go-project-management/internal/platform/http"
	"go-project-management/internal/user/repository"

	"github.com/gin-gonic/gin"
)

func TestHealthEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := httpserver.NewRouter(repository.NewInMemoryRepository(), nil, nil, nil, "test-secret-key")

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}
