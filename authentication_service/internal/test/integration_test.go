package test

import (
	"net/http"
	"testing"
)

func TestIntegration_FullUserFlow(t *testing.T) {
	router, db := SetupTestServer(t)
	defer db.Close()

	var token string
	var refreshToken string
	var userID float64

	t.Run("1. Register user", func(t *testing.T) {
		body := map[string]interface{}{
			"email":      "integration@example.com",
			"password":   "TestPass123!",
			"first_name": "Integration",
			"last_name":  "Test",
		}
		w := DoRequest(t, router, "POST", "/api/v1/auth/register", body, nil)

		if w.Code != http.StatusCreated {
			t.Errorf("Expected status 201, got %d", w.Code)
		}

		var response map[string]interface{}
		ParseResponse(t, w, &response)

		userID = response["user_id"].(float64)
		if userID == 0 {
			t.Error("Expected user ID")
		}
		if response["message"] == nil {
			t.Error("Expected message")
		}
	})

	t.Run("2. Verify email with OTP", func(t *testing.T) {
		// Get OTP from database
		var otp string
		err := db.DB.QueryRow("SELECT otp FROM email_verifications WHERE user_id = ?", int64(userID)).Scan(&otp)
		if err != nil {
			t.Fatalf("Failed to get OTP: %v", err)
		}

		body := map[string]interface{}{
			"email": "integration@example.com",
			"otp":   otp,
		}
		w := DoRequest(t, router, "POST", "/api/v1/auth/verify", body, nil)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		ParseResponse(t, w, &response)

		if response["success"] != true {
			t.Error("Expected success true")
		}
		if response["token"] == nil {
			t.Error("Expected token after verification")
		}

		token = response["token"].(string)
		refreshToken = response["refresh_token"].(string)
	})

	t.Run("3. Login with verified user", func(t *testing.T) {
		body := map[string]interface{}{
			"username": "integration@example.com",
			"password": "TestPass123!",
		}
		w := DoRequest(t, router, "POST", "/api/v1/auth/login", body, nil)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		ParseResponse(t, w, &response)

		if response["token"] == nil {
			t.Error("Expected token")
		}
		token = response["token"].(string)
		refreshToken = response["refresh_token"].(string)
	})

	t.Run("4. Get profile", func(t *testing.T) {
		headers := map[string]string{
			"Authorization": "Bearer " + token,
		}
		w := DoRequest(t, router, "GET", "/api/v1/profile", nil, headers)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		ParseResponse(t, w, &response)

		if response["email"] != "integration@example.com" {
			t.Errorf("Expected email integration@example.com, got %v", response["email"])
		}
	})

	t.Run("5. Validate token", func(t *testing.T) {
		body := map[string]interface{}{
			"token": token,
		}
		w := DoRequest(t, router, "POST", "/api/v1/auth/validate", body, nil)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		ParseResponse(t, w, &response)

		if response["valid"] != true {
			t.Error("Expected valid token")
		}
	})

	t.Run("6. Refresh token", func(t *testing.T) {
		body := map[string]interface{}{
			"refresh_token": refreshToken,
		}
		w := DoRequest(t, router, "POST", "/api/v1/auth/refresh", body, nil)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		ParseResponse(t, w, &response)

		if response["token"] == nil {
			t.Error("Expected new token")
		}
		token = response["token"].(string)
	})

	t.Run("7. Logout", func(t *testing.T) {
		body := map[string]interface{}{
			"refresh_token": refreshToken,
		}
		headers := map[string]string{
			"Authorization": "Bearer " + token,
		}
		w := DoRequest(t, router, "POST", "/api/v1/logout", body, headers)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		ParseResponse(t, w, &response)

		if response["success"] != true {
			t.Error("Expected success true")
		}
	})
}

func TestIntegration_ForgotPasswordFlow(t *testing.T) {
	router, db := SetupTestServer(t)
	defer db.Close()

	var userID float64

	t.Run("1. Register and verify user", func(t *testing.T) {
		body := map[string]interface{}{
			"email":      "forgot@example.com",
			"password":   "TestPass123!",
			"first_name": "Forgot",
			"last_name":  "Test",
		}
		w := DoRequest(t, router, "POST", "/api/v1/auth/register", body, nil)

		var response map[string]interface{}
		ParseResponse(t, w, &response)
		userID = response["user_id"].(float64)

		// Get OTP and verify
		var otp string
		err := db.DB.QueryRow("SELECT otp FROM email_verifications WHERE user_id = ?", int64(userID)).Scan(&otp)
		if err != nil {
			t.Fatalf("Failed to get OTP: %v", err)
		}

		verifyBody := map[string]interface{}{
			"email": "forgot@example.com",
			"otp":   otp,
		}
		w = DoRequest(t, router, "POST", "/api/v1/auth/verify", verifyBody, nil)
		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}
	})

	t.Run("2. Request password reset", func(t *testing.T) {
		body := map[string]interface{}{
			"email": "forgot@example.com",
		}
		w := DoRequest(t, router, "POST", "/api/v1/auth/forgot-password", body, nil)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		ParseResponse(t, w, &response)
		if response["success"] != true {
			t.Error("Expected success true")
		}
	})

	t.Run("3. Reset password with OTP", func(t *testing.T) {
		// Get reset OTP from database
		var otp string
		err := db.DB.QueryRow("SELECT otp FROM password_resets WHERE user_id = ?", int64(userID)).Scan(&otp)
		if err != nil {
			t.Fatalf("Failed to get reset OTP: %v", err)
		}

		body := map[string]interface{}{
			"email":        "forgot@example.com",
			"otp":          otp,
			"new_password": "NewTestPass123!",
		}
		w := DoRequest(t, router, "POST", "/api/v1/auth/reset-password", body, nil)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		ParseResponse(t, w, &response)
		if response["success"] != true {
			t.Error("Expected success true")
		}
	})

	t.Run("4. Login with new password", func(t *testing.T) {
		body := map[string]interface{}{
			"username": "forgot@example.com",
			"password": "NewTestPass123!",
		}
		w := DoRequest(t, router, "POST", "/api/v1/auth/login", body, nil)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		ParseResponse(t, w, &response)
		if response["token"] == nil {
			t.Error("Expected token after password reset")
		}
	})
}

func TestIntegration_ConcurrentRequests(t *testing.T) {
	router, db := SetupTestServer(t)
	defer db.Close()

	t.Run("concurrent registrations", func(t *testing.T) {
		emails := []string{
			"concurrent1@example.com",
			"concurrent2@example.com",
			"concurrent3@example.com",
		}

		done := make(chan bool, len(emails))
		for _, email := range emails {
			go func(e string) {
				body := map[string]interface{}{
					"email":      e,
					"password":   "TestPass123!",
					"first_name": "Concurrent",
					"last_name":  "Test",
				}
				w := DoRequest(t, router, "POST", "/api/v1/auth/register", body, nil)
				if w.Code != http.StatusCreated && w.Code != http.StatusConflict {
					t.Errorf("Registration for %s failed with status %d", e, w.Code)
				}
				done <- true
			}(email)
		}

		for i := 0; i < len(emails); i++ {
			<-done
		}

		// Verify all users were created
		var count int
		err := db.DB.QueryRow("SELECT COUNT(*) FROM users WHERE email IN (?,?,?)", emails[0], emails[1], emails[2]).Scan(&count)
		if err != nil {
			t.Errorf("Failed to query users: %v", err)
		}
		if count != 3 {
			t.Errorf("Expected 3 users, got %d", count)
		}
	})
}

func TestIntegration_EdgeCases(t *testing.T) {
	router, db := SetupTestServer(t)
	defer db.Close()

	t.Run("register with empty fields", func(t *testing.T) {
		testCases := []struct {
			name string
			body map[string]interface{}
		}{
			{
				name: "empty email",
				body: map[string]interface{}{
					"email":    "",
					"password": "TestPass123!",
				},
			},
			{
				name: "empty password",
				body: map[string]interface{}{
					"email":    "test@example.com",
					"password": "",
				},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				w := DoRequest(t, router, "POST", "/api/v1/auth/register", tc.body, nil)
				if w.Code != http.StatusBadRequest {
					t.Errorf("Expected status 400, got %d", w.Code)
				}
			})
		}
	})

	t.Run("login with invalid credentials", func(t *testing.T) {
		body := map[string]interface{}{
			"username": "nonexistent@example.com",
			"password": "wrongpassword",
		}
		w := DoRequest(t, router, "POST", "/api/v1/auth/login", body, nil)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", w.Code)
		}
	})

	t.Run("access protected route without token", func(t *testing.T) {
		w := DoRequest(t, router, "GET", "/api/v1/profile", nil, nil)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("Expected status 401, got %d", w.Code)
		}
	})
}
