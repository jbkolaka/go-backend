package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"authentication_service/internal/config"
	"authentication_service/internal/database"
	"authentication_service/internal/services"

	"github.com/gin-gonic/gin"
)

func setupTestHandler(t *testing.T) (*gin.Engine, *services.AuthService) {
	db, err := database.NewSQLiteDB(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	cfg := config.LoadConfig()
	cfg.AppEnv = "test"

	authService := services.NewAuthService(db.DB, nil)
	authHandler := NewAuthHandler(authService)

	router := gin.Default()
	router.POST("/register", authHandler.Register)
	router.POST("/login", authHandler.Login)
	router.POST("/verify", authHandler.VerifyEmail)
	router.POST("/resend-otp", authHandler.ResendVerificationOTP)
	router.POST("/forgot-password", authHandler.ForgotPassword)
	router.PUT("/reset-password", authHandler.ResetPassword)

	return router, authService
}

func TestAuthHandler_Register(t *testing.T) {
	router, _ := setupTestHandler(t)

	t.Run("successful registration", func(t *testing.T) {
		body := map[string]interface{}{
			"email":      "test@example.com",
			"password":   "TestPass123!",
			"first_name": "John",
			"last_name":  "Doe",
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("Expected status 201, got %d", w.Code)
		}

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		if err != nil {
			t.Fatalf("Failed to parse response: %v", err)
		}
		if response["user_id"] == nil {
			t.Error("Expected user_id in response")
		}
	})

	t.Run("registration with empty email", func(t *testing.T) {
		body := map[string]interface{}{
			"email":    "",
			"password": "TestPass123!",
		}
		jsonBody, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", w.Code)
		}
	})
}
