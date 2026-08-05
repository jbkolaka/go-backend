package internal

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

func setupIntegrationTest(t *testing.T) *gin.Engine {
	db, err := database.NewSQLiteDB(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	cfg := config.LoadConfig()
	cfg.AppEnv = "test"

	// Pass nil for RabbitMQ client
	router := routes.SetupRouter(db, cfg, nil)
	return router
}

func TestIntegration_FullFlow(t *testing.T) {
	router := setupIntegrationTest(t)

	// 1. Register
	registerBody := map[string]interface{}{
		"email":      "integration@example.com",
		"password":   "TestPass123!",
		"first_name": "Integration",
		"last_name":  "Test",
	}
	jsonBody, _ := json.Marshal(registerBody)

	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Registration failed: %d", w.Code)
	}

	var registerResp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &registerResp)
	userID := registerResp["user_id"].(float64)

	// 2. Login
	loginBody := map[string]interface{}{
		"username": "integration@example.com",
		"password": "TestPass123!",
	}
	jsonLogin, _ := json.Marshal(loginBody)

	req, _ = http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonLogin))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Login failed: %d", w.Code)
	}

	var loginResp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &loginResp)
	token := loginResp["token"].(string)

	// 3. Get Profile
	req, _ = http.NewRequest("GET", "/api/v1/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Profile request failed: %d", w.Code)
	}

	t.Logf("Integration test passed! User ID: %v", userID)
}
