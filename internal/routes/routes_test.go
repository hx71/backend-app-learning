package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"app-learning-backend/internal/config"

	"github.com/gin-gonic/gin"
)

func TestVersionEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := config.Config{
		AppVersion:  "1.2.3",
		FrontendURL: "http://localhost:8001",
		JWTSecret:   "test-secret",
	}

	router := SetupRouter(nil, cfg)

	req := httptest.NewRequest(http.MethodGet, "/api/version", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode JSON response: %v", err)
	}

	if body["version"] != "1.2.3" {
		t.Fatalf("expected version %q, got %q", "1.2.3", body["version"])
	}
}
