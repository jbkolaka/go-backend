package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestUser(t *testing.T) {
	t.Run("user struct fields", func(t *testing.T) {
		now := time.Now()
		user := User{
			ID:          1,
			Email:       "test@example.com",
			FirstName:   "John",
			LastName:    "Doe",
			PhoneNumber: "1234567890",
			Password:    "hashedpassword",
			Role:        "user",
			Avatar:      "avatar.jpg",
			IsVerified:  true,
			CreatedAt:   now,
			UpdatedAt:   now,
		}

		if user.ID != 1 {
			t.Errorf("Expected ID 1, got %d", user.ID)
		}
		if user.Email != "test@example.com" {
			t.Errorf("Expected email test@example.com, got %s", user.Email)
		}
		if user.FirstName != "John" {
			t.Errorf("Expected first name John, got %s", user.FirstName)
		}
	})

	t.Run("user JSON serialization", func(t *testing.T) {
		user := User{
			ID:         1,
			Email:      "test@example.com",
			FirstName:  "John",
			LastName:   "Doe",
			Password:   "hashedpassword",
			Role:       "user",
			IsVerified: true,
		}

		data, err := json.Marshal(user)
		if err != nil {
			t.Fatalf("Failed to marshal user: %v", err)
		}

		var unmarshaled User
		err = json.Unmarshal(data, &unmarshaled)
		if err != nil {
			t.Fatalf("Failed to unmarshal user: %v", err)
		}

		if unmarshaled.ID != user.ID {
			t.Errorf("Expected ID %d, got %d", user.ID, unmarshaled.ID)
		}
		if unmarshaled.Password != "" {
			t.Errorf("Expected password to be omitted from JSON, got %s", unmarshaled.Password)
		}
	})
}

func TestRegisterRequest(t *testing.T) {
	t.Run("register request JSON", func(t *testing.T) {
		req := RegisterRequest{
			Email:     "test@example.com",
			Password:  "TestPass123!",
			FirstName: "John",
			LastName:  "Doe",
		}

		data, err := json.Marshal(req)
		if err != nil {
			t.Fatalf("Failed to marshal request: %v", err)
		}

		var unmarshaled RegisterRequest
		err = json.Unmarshal(data, &unmarshaled)
		if err != nil {
			t.Fatalf("Failed to unmarshal request: %v", err)
		}

		if unmarshaled.Email != req.Email {
			t.Errorf("Expected email %s, got %s", req.Email, unmarshaled.Email)
		}
	})
}

func TestLoginRequest(t *testing.T) {
	t.Run("login request JSON", func(t *testing.T) {
		req := LoginRequest{
			Username: "test@example.com",
			Password: "TestPass123!",
		}

		data, err := json.Marshal(req)
		if err != nil {
			t.Fatalf("Failed to marshal request: %v", err)
		}

		var unmarshaled LoginRequest
		err = json.Unmarshal(data, &unmarshaled)
		if err != nil {
			t.Fatalf("Failed to unmarshal request: %v", err)
		}

		if unmarshaled.Username != req.Username {
			t.Errorf("Expected username %s, got %s", req.Username, unmarshaled.Username)
		}
	})
}

func TestAuthResponse(t *testing.T) {
	t.Run("auth response JSON", func(t *testing.T) {
		resp := AuthResponse{
			Token:        "test-token",
			RefreshToken: "test-refresh",
			UserID:       1,
			Message:      "success",
		}

		data, err := json.Marshal(resp)
		if err != nil {
			t.Fatalf("Failed to marshal response: %v", err)
		}

		var unmarshaled AuthResponse
		err = json.Unmarshal(data, &unmarshaled)
		if err != nil {
			t.Fatalf("Failed to unmarshal response: %v", err)
		}

		if unmarshaled.Token != "test-token" {
			t.Errorf("Expected token test-token, got %s", unmarshaled.Token)
		}
	})
}
