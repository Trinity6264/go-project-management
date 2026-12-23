package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	httpserver "go-project-management/internal/platform/http"
)

func TestHealthEndpoint(t *testing.T) {
	router := httpserver.NewRouter()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}
