package services

import (
	"testing"

	"authentication_service/internal/database"
)

func setupTestDB(t *testing.T) *database.Database {
	db, err := database.NewSQLiteDB(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	return db
}

func TestAuthService_RegisterUser(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewAuthService(db.DB, nil)

	t.Run("successful registration", func(t *testing.T) {
		userID, message, err := service.RegisterUser(
			"test@example.com",
			"TestPass123!",
			"John",
			"Doe",
			"1234567890",
			"user",
			"avatar.jpg",
		)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if userID == 0 {
			t.Error("Expected user ID, got 0")
		}
		if message == "" {
			t.Error("Expected message, got empty")
		}

		var count int
		err = db.DB.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", "test@example.com").Scan(&count)
		if err != nil {
			t.Errorf("Failed to query user: %v", err)
		}
		if count != 1 {
			t.Errorf("Expected 1 user, got %d", count)
		}
	})

	t.Run("duplicate email", func(t *testing.T) {
		_, _, err := service.RegisterUser(
			"duplicate@example.com",
			"TestPass123!",
			"John",
			"Doe",
			"",
			"user",
			"",
		)
		if err != nil {
			t.Fatalf("First registration failed: %v", err)
		}

		_, _, err = service.RegisterUser(
			"duplicate@example.com",
			"TestPass123!",
			"John",
			"Doe",
			"",
			"user",
			"",
		)
		if err == nil {
			t.Error("Expected error for duplicate email, got nil")
		}
	})

	t.Run("invalid email", func(t *testing.T) {
		_, _, err := service.RegisterUser(
			"invalid-email",
			"TestPass123!",
			"John",
			"Doe",
			"",
			"user",
			"",
		)
		if err == nil {
			t.Error("Expected error for invalid email, got nil")
		}
	})

	t.Run("weak password", func(t *testing.T) {
		_, _, err := service.RegisterUser(
			"weak@example.com",
			"123",
			"John",
			"Doe",
			"",
			"user",
			"",
		)
		if err == nil {
			t.Error("Expected error for weak password, got nil")
		}
	})
}

func TestAuthService_LoginUser(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewAuthService(db.DB, nil)

	// Create a user
	_, _, err := service.RegisterUser(
		"login@example.com",
		"TestPass123!",
		"John",
		"Doe",
		"",
		"user",
		"",
	)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Verify the user manually
	_, err = db.DB.Exec("UPDATE users SET is_verified = 1 WHERE email = ?", "login@example.com")
	if err != nil {
		t.Fatalf("Failed to verify user: %v", err)
	}

	t.Run("successful login", func(t *testing.T) {
		token, refreshToken, userID, err := service.LoginUser("login@example.com", "TestPass123!")
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if token == "" {
			t.Error("Expected token, got empty")
		}
		if refreshToken == "" {
			t.Error("Expected refresh token, got empty")
		}
		if userID == 0 {
			t.Error("Expected user ID, got 0")
		}
	})

	t.Run("invalid password", func(t *testing.T) {
		_, _, _, err := service.LoginUser("login@example.com", "wrongpassword")
		if err == nil {
			t.Error("Expected error for invalid password, got nil")
		}
	})

	t.Run("non-existent user", func(t *testing.T) {
		_, _, _, err := service.LoginUser("nonexistent@example.com", "TestPass123!")
		if err == nil {
			t.Error("Expected error for non-existent user, got nil")
		}
	})
}

func TestAuthService_ResendVerificationOTP(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewAuthService(db.DB, nil)

	// Create a user
	userID, _, err := service.RegisterUser(
		"resend@example.com",
		"TestPass123!",
		"John",
		"Doe",
		"",
		"user",
		"",
	)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	t.Run("resend OTP", func(t *testing.T) {
		err := service.ResendVerificationOTP("resend@example.com")
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		var count int
		err = db.DB.QueryRow("SELECT COUNT(*) FROM email_verifications WHERE user_id = ?", userID).Scan(&count)
		if err != nil {
			t.Errorf("Failed to query verifications: %v", err)
		}
		if count != 1 {
			t.Errorf("Expected 1 verification record, got %d", count)
		}
	})
}

func TestAuthService_ForgotPassword(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewAuthService(db.DB, nil)

	// Create a verified user
	userID, _, err := service.RegisterUser(
		"forgot@example.com",
		"TestPass123!",
		"John",
		"Doe",
		"",
		"user",
		"",
	)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	_, err = db.DB.Exec("UPDATE users SET is_verified = 1 WHERE id = ?", userID)
	if err != nil {
		t.Fatalf("Failed to verify user: %v", err)
	}

	t.Run("forgot password", func(t *testing.T) {
		err := service.ForgotPassword("forgot@example.com")
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		var count int
		err = db.DB.QueryRow("SELECT COUNT(*) FROM password_resets WHERE user_id = ?", userID).Scan(&count)
		if err != nil {
			t.Errorf("Failed to query resets: %v", err)
		}
		if count != 1 {
			t.Errorf("Expected 1 reset record, got %d", count)
		}
	})
}

func TestAuthService_ValidateToken(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewAuthService(db.DB, nil)

	// Create and verify a user
	userID, _, err := service.RegisterUser(
		"validate@example.com",
		"TestPass123!",
		"John",
		"Doe",
		"",
		"user",
		"",
	)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	_, err = db.DB.Exec("UPDATE users SET is_verified = 1 WHERE id = ?", userID)
	if err != nil {
		t.Fatalf("Failed to verify user: %v", err)
	}

	token, _, _, err := service.LoginUser("validate@example.com", "TestPass123!")
	if err != nil {
		t.Fatalf("Failed to login: %v", err)
	}

	t.Run("validate valid token", func(t *testing.T) {
		valid, userID, err := service.ValidateToken(token)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if !valid {
			t.Error("Expected valid token")
		}
		if userID == 0 {
			t.Error("Expected user ID")
		}
	})

	t.Run("validate invalid token", func(t *testing.T) {
		valid, _, err := service.ValidateToken("invalid-token")
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if valid {
			t.Error("Expected invalid token")
		}
	})
}

func TestAuthService_RefreshToken(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewAuthService(db.DB, nil)

	// Create and verify a user
	userID, _, err := service.RegisterUser(
		"refresh@example.com",
		"TestPass123!",
		"John",
		"Doe",
		"",
		"user",
		"",
	)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	_, err = db.DB.Exec("UPDATE users SET is_verified = 1 WHERE id = ?", userID)
	if err != nil {
		t.Fatalf("Failed to verify user: %v", err)
	}

	_, refreshToken, _, err := service.LoginUser("refresh@example.com", "TestPass123!")
	if err != nil {
		t.Fatalf("Failed to login: %v", err)
	}

	t.Run("refresh token", func(t *testing.T) {
		newToken, newRefreshToken, err := service.RefreshToken(refreshToken)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if newToken == "" {
			t.Error("Expected new token, got empty")
		}
		if newRefreshToken == "" {
			t.Error("Expected new refresh token, got empty")
		}
	})

	t.Run("refresh with invalid token", func(t *testing.T) {
		_, _, err := service.RefreshToken("invalid-token")
		if err == nil {
			t.Error("Expected error for invalid token, got nil")
		}
	})
}

func TestAuthService_Logout(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewAuthService(db.DB, nil)

	// Create and verify a user
	userID, _, err := service.RegisterUser(
		"logout@example.com",
		"TestPass123!",
		"John",
		"Doe",
		"",
		"user",
		"",
	)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	_, err = db.DB.Exec("UPDATE users SET is_verified = 1 WHERE id = ?", userID)
	if err != nil {
		t.Fatalf("Failed to verify user: %v", err)
	}

	_, refreshToken, _, err := service.LoginUser("logout@example.com", "TestPass123!")
	if err != nil {
		t.Fatalf("Failed to login: %v", err)
	}

	t.Run("successful logout", func(t *testing.T) {
		err := service.Logout(refreshToken)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
	})
}
