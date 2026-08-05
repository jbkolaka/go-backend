package services

import (
	"testing"
	"time"

	"authentication_service/internal/config"
)

func TestJWTService_GenerateTokens(t *testing.T) {
	cfg := &config.JWTConfig{
		SecretKey:     "test-secret-key",
		AccessExpiry:  time.Hour,
		RefreshExpiry: time.Hour * 24,
		Issuer:        "test-issuer",
	}
	service := NewJWTService(cfg)

	userID := int64(123)
	email := "test@example.com"
	role := "user"

	t.Run("generate tokens", func(t *testing.T) {
		accessToken, refreshToken, err := service.GenerateTokens(userID, email, role)
		if err != nil {
			t.Fatalf("Failed to generate tokens: %v", err)
		}

		if accessToken == "" {
			t.Error("Expected access token, got empty")
		}
		if refreshToken == "" {
			t.Error("Expected refresh token, got empty")
		}

		claims, err := service.ValidateAccessToken(accessToken)
		if err != nil {
			t.Errorf("Failed to validate access token: %v", err)
		}
		if claims.UserID != userID {
			t.Errorf("Expected user ID %d, got %d", userID, claims.UserID)
		}
	})
}

func TestJWTService_ValidateToken(t *testing.T) {
	cfg := &config.JWTConfig{
		SecretKey:     "test-secret-key",
		AccessExpiry:  time.Hour,
		RefreshExpiry: time.Hour * 24,
		Issuer:        "test-issuer",
	}
	service := NewJWTService(cfg)

	t.Run("valid token", func(t *testing.T) {
		token, _, err := service.GenerateTokens(1, "test@example.com", "user")
		if err != nil {
			t.Fatalf("Failed to generate token: %v", err)
		}

		claims, err := service.ValidateToken(token)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
		if claims == nil {
			t.Error("Expected claims, got nil")
		}
	})

	t.Run("invalid token", func(t *testing.T) {
		_, err := service.ValidateToken("invalid-token")
		if err == nil {
			t.Error("Expected error for invalid token, got nil")
		}
	})

	t.Run("expired token", func(t *testing.T) {
		cfg := &config.JWTConfig{
			SecretKey:     "test-secret-key",
			AccessExpiry:  time.Millisecond,
			RefreshExpiry: time.Millisecond,
			Issuer:        "test-issuer",
		}
		service := NewJWTService(cfg)

		token, _, err := service.GenerateTokens(1, "test@example.com", "user")
		if err != nil {
			t.Fatalf("Failed to generate token: %v", err)
		}

		time.Sleep(2 * time.Millisecond)

		_, err = service.ValidateToken(token)
		if err == nil {
			t.Error("Expected error for expired token, got nil")
		}
	})
}

// Benchmarks
func BenchmarkGenerateTokens(b *testing.B) {
	cfg := &config.JWTConfig{
		SecretKey:     "test-secret-key",
		AccessExpiry:  time.Hour,
		RefreshExpiry: time.Hour * 24,
		Issuer:        "test-issuer",
	}
	service := NewJWTService(cfg)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, err := service.GenerateTokens(int64(i), "test@example.com", "user")
		if err != nil {
			b.Fatalf("Failed to generate tokens: %v", err)
		}
	}
}

func BenchmarkValidateToken(b *testing.B) {
	cfg := &config.JWTConfig{
		SecretKey:     "test-secret-key",
		AccessExpiry:  time.Hour,
		RefreshExpiry: time.Hour * 24,
		Issuer:        "test-issuer",
	}
	service := NewJWTService(cfg)
	token, _, err := service.GenerateTokens(1, "test@example.com", "user")
	if err != nil {
		b.Fatalf("Failed to generate token: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := service.ValidateToken(token)
		if err != nil {
			b.Fatalf("Token validation failed: %v", err)
		}
	}
}
