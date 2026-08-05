package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"authentication_service/internal/config"
	"authentication_service/internal/database"
	"authentication_service/internal/routes"

	"github.com/gin-gonic/gin"
)

// SetupTestServer creates a test server and database
func SetupTestServer(t *testing.T) (*gin.Engine, *database.Database) {
	db, err := database.NewSQLiteDB(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	cfg := config.LoadConfig()
	cfg.AppEnv = "test"

	// Fix: Pass nil for RabbitMQ client (tests don't need it)
	router := routes.SetupRouter(db, cfg, nil)
	return router, db
}

// DoRequest performs an HTTP request and returns the response recorder
func DoRequest(t *testing.T, router *gin.Engine, method, path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	var reqBody []byte
	if body != nil {
		var err error
		reqBody, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("Failed to marshal request body: %v", err)
		}
	}

	req, err := http.NewRequest(method, path, bytes.NewBuffer(reqBody))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

// ParseResponse parses the response body into the target
func ParseResponse(t *testing.T, w *httptest.ResponseRecorder, target interface{}) {
	err := json.Unmarshal(w.Body.Bytes(), target)
	if err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}
}
