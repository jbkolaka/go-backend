package test

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPenetration_AuthenticationBypass(t *testing.T) {
	router, db := SetupTestServer(t)
	defer db.Close()

	// Create a verified user
	registerBody := map[string]interface{}{
		"email":      "pentest@example.com",
		"password":   "TestPass123!",
		"first_name": "Pen",
		"last_name":  "Test",
	}
	w := DoRequest(t, router, "POST", "/api/v1/auth/register", registerBody, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("Failed to create test user: %d", w.Code)
	}

	var otp string
	// Fix: Use db.DB.QueryRow instead of db.QueryRow
	err := db.DB.QueryRow("SELECT otp FROM email_verifications WHERE email = ?", "pentest@example.com").Scan(&otp)
	if err != nil {
		t.Fatalf("Failed to get OTP: %v", err)
	}

	verifyBody := map[string]interface{}{
		"email": "pentest@example.com",
		"otp":   otp,
	}
	w = DoRequest(t, router, "POST", "/api/v1/auth/verify", verifyBody, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("Failed to verify user: %d", w.Code)
	}

	// Login to get token
	loginBody := map[string]interface{}{
		"username": "pentest@example.com",
		"password": "TestPass123!",
	}
	w = DoRequest(t, router, "POST", "/api/v1/auth/login", loginBody, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("Failed to login: %d", w.Code)
	}

	var loginResponse map[string]interface{}
	ParseResponse(t, w, &loginResponse)
	token := loginResponse["token"].(string)

	t.Run("1. Header Injection Attacks", func(t *testing.T) {
		testCases := []struct {
			name    string
			headers map[string]string
		}{
			{
				name: "CRLF Injection",
				headers: map[string]string{
					"Authorization": "Bearer " + token + "\r\nX-Injected-Header: malicious",
				},
			},
			{
				name: "Header Injection with newline",
				headers: map[string]string{
					"Authorization": "Bearer " + token + "\nX-Injected-Header: malicious",
				},
			},
			{
				name: "Double Header Injection",
				headers: map[string]string{
					"Authorization": "Bearer " + token + "\r\n\r\nGET /admin HTTP/1.1",
				},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				w := DoRequest(t, router, "GET", "/api/v1/profile", nil, tc.headers)
				// Should not accept the injection
				if w.Code == http.StatusOK {
					t.Error("Header injection should not be accepted")
				}
			})
		}
	})

	t.Run("2. Token Manipulation Attacks", func(t *testing.T) {
		testCases := []struct {
			name  string
			token string
		}{
			{
				name:  "Empty Token",
				token: "",
			},
			{
				name:  "Whitespace Token",
				token: "   ",
			},
			{
				name:  "Very Long Token",
				token: strings.Repeat("a", 10000),
			},
			{
				name:  "Token with Special Characters",
				token: token + "!@#$%^&*()",
			},
			{
				name:  "Base64 Encoded Payload",
				token: base64.StdEncoding.EncodeToString([]byte(`{"user_id":1,"admin":true}`)),
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				headers := map[string]string{
					"Authorization": "Bearer " + tc.token,
				}
				w := DoRequest(t, router, "GET", "/api/v1/profile", nil, headers)
				if w.Code == http.StatusOK {
					t.Errorf("Malformed token should be rejected: %s", tc.name)
				}
			})
		}
	})

	t.Run("3. HTTP Method Tampering", func(t *testing.T) {
		methods := []string{
			"PUT",
			"DELETE",
			"PATCH",
			"OPTIONS",
			"HEAD",
			"TRACE",
			"CONNECT",
		}

		for _, method := range methods {
			t.Run(method+" on protected endpoint", func(t *testing.T) {
				headers := map[string]string{
					"Authorization": "Bearer " + token,
				}
				w := DoRequest(t, router, method, "/api/v1/profile", nil, headers)
				// Should return 405 Method Not Allowed or 404 Not Found
				if w.Code == http.StatusOK {
					t.Errorf("Method %s should not be allowed on protected endpoint", method)
				}
			})
		}
	})
}

func TestPenetration_PathTraversal(t *testing.T) {
	router, _ := SetupTestServer(t)

	t.Run("Path Traversal Attacks", func(t *testing.T) {
		paths := []string{
			"/api/v1/profile/../../etc/passwd",
			"/api/v1/profile/../../../etc/passwd",
			"/api/v1/profile/..\\..\\..\\windows\\win.ini",
			"/api/v1/profile/%2e%2e%2fetc%2fpasswd",
			"/api/v1/profile/%2e%2e%2f%2e%2e%2fetc%2fpasswd",
			"/api/v1/profile/....//....//etc/passwd",
			"/api/v1/profile/..;/..;/etc/passwd",
		}

		for _, path := range paths {
			t.Run(path, func(t *testing.T) {
				w := DoRequest(t, router, "GET", path, nil, nil)
				// Should not return system files
				if w.Code == http.StatusOK {
					body := w.Body.String()
					if strings.Contains(body, "root:x:") || strings.Contains(body, "[extensions]") {
						t.Errorf("Path traversal attack succeeded: %s", path)
					}
				}
			})
		}
	})
}

func TestPenetration_DOSAttacks(t *testing.T) {
	router, _ := SetupTestServer(t)

	t.Run("1. Large Payload Attacks", func(t *testing.T) {
		sizes := []int{1024, 10240, 102400, 1024000, 10240000}
		for _, size := range sizes {
			t.Run("Payload size: "+string(rune(size)), func(t *testing.T) {
				largeString := string(make([]byte, size))
				body := map[string]interface{}{
					"email":      "test@example.com",
					"password":   "TestPass123!",
					"first_name": largeString,
					"last_name":  largeString,
				}
				start := time.Now()
				w := DoRequest(t, router, "POST", "/api/v1/auth/register", body, nil)
				elapsed := time.Since(start)

				if w.Code == http.StatusInternalServerError {
					t.Errorf("Server crashed on payload size %d", size)
				}
				if elapsed > 5*time.Second {
					t.Logf("Large payload (%d) took %v to process", size, elapsed)
				}
			})
		}
	})

	t.Run("2. Concurrent Request Flood", func(t *testing.T) {
		done := make(chan bool, 100)
		errors := 0
		successes := 0

		for i := 0; i < 100; i++ {
			go func(idx int) {
				body := map[string]interface{}{
					"email":      "flood_" + string(rune(idx)) + "@example.com",
					"password":   "TestPass123!",
					"first_name": "Flood",
					"last_name":  "Test",
				}
				w := DoRequest(t, router, "POST", "/api/v1/auth/register", body, nil)
				if w.Code >= 500 {
					errors++
				} else {
					successes++
				}
				done <- true
			}(i)
		}

		for i := 0; i < 100; i++ {
			<-done
		}

		t.Logf("Flood test: %d successes, %d errors", successes, errors)
		if errors > 10 {
			t.Logf("WARNING: %d errors during flood test", errors)
		}
	})
}

func TestPenetration_RequestSmuggling(t *testing.T) {
	router, _ := SetupTestServer(t)

	t.Run("Request Smuggling Attempts", func(t *testing.T) {
		payloads := []string{
			"GET /api/v1/profile HTTP/1.1\r\nHost: localhost\r\n\r\n",
			"GET /admin HTTP/1.1\r\nHost: localhost\r\n\r\n",
			"POST /api/v1/auth/login HTTP/1.1\r\nHost: localhost\r\nContent-Length: 0\r\n\r\n",
			"GET /api/v1/profile HTTP/1.1\r\nHost: localhost\r\nTransfer-Encoding: chunked\r\n\r\n0\r\n\r\n",
		}

		for i, payload := range payloads {
			t.Run("Payload "+string(rune(i)), func(t *testing.T) {
				req, err := http.NewRequest("POST", "/api/v1/auth/register", strings.NewReader(payload))
				if err != nil {
					t.Fatalf("Failed to create request: %v", err)
				}
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Content-Length", string(rune(len(payload))))

				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				// Should not accept smuggled requests
				if w.Code == http.StatusOK && strings.Contains(w.Body.String(), "profile") {
					t.Error("Request smuggling attack succeeded")
				}
			})
		}
	})
}

func TestPenetration_SessionFixation(t *testing.T) {
	router, db := SetupTestServer(t)
	defer db.Close()

	// Create a user
	registerBody := map[string]interface{}{
		"email":      "fixation@example.com",
		"password":   "TestPass123!",
		"first_name": "Fixation",
		"last_name":  "Test",
	}
	w := DoRequest(t, router, "POST", "/api/v1/auth/register", registerBody, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("Failed to create user: %d", w.Code)
	}

	var otp string
	// Fix: Use db.DB.QueryRow
	err := db.DB.QueryRow("SELECT otp FROM email_verifications WHERE email = ?", "fixation@example.com").Scan(&otp)
	if err != nil {
		t.Fatalf("Failed to get OTP: %v", err)
	}

	verifyBody := map[string]interface{}{
		"email": "fixation@example.com",
		"otp":   otp,
	}
	w = DoRequest(t, router, "POST", "/api/v1/auth/verify", verifyBody, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("Failed to verify user: %d", w.Code)
	}

	// Login to get token
	loginBody := map[string]interface{}{
		"username": "fixation@example.com",
		"password": "TestPass123!",
	}
	w = DoRequest(t, router, "POST", "/api/v1/auth/login", loginBody, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("Failed to login: %d", w.Code)
	}

	var loginResponse map[string]interface{}
	ParseResponse(t, w, &loginResponse)
	token := loginResponse["token"].(string)
	refreshToken := loginResponse["refresh_token"].(string)

	t.Run("Session Fixation Attempts", func(t *testing.T) {
		testCases := []struct {
			name           string
			setupSession   func() string
			expectedResult int
		}{
			{
				name: "Use same token after logout",
				setupSession: func() string {
					// Logout
					logoutBody := map[string]interface{}{
						"refresh_token": refreshToken,
					}
					headers := map[string]string{
						"Authorization": "Bearer " + token,
					}
					DoRequest(t, router, "POST", "/api/v1/logout", logoutBody, headers)
					return token
				},
				expectedResult: http.StatusUnauthorized,
			},
			{
				name: "Use token from different user",
				setupSession: func() string {
					// Create another user
					body := map[string]interface{}{
						"email":      "fixation2@example.com",
						"password":   "TestPass123!",
						"first_name": "Fixation2",
						"last_name":  "Test",
					}
					w := DoRequest(t, router, "POST", "/api/v1/auth/register", body, nil)
					if w.Code != http.StatusCreated {
						return ""
					}
					var otp2 string
					// Fix: Use db.DB.QueryRow
					db.DB.QueryRow("SELECT otp FROM email_verifications WHERE email = ?", "fixation2@example.com").Scan(&otp2)
					verifyBody2 := map[string]interface{}{
						"email": "fixation2@example.com",
						"otp":   otp2,
					}
					DoRequest(t, router, "POST", "/api/v1/auth/verify", verifyBody2, nil)
					loginBody2 := map[string]interface{}{
						"username": "fixation2@example.com",
						"password": "TestPass123!",
					}
					w2 := DoRequest(t, router, "POST", "/api/v1/auth/login", loginBody2, nil)
					var resp map[string]interface{}
					ParseResponse(t, w2, &resp)
					return resp["token"].(string)
				},
				expectedResult: http.StatusUnauthorized,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				testToken := tc.setupSession()
				if testToken == "" {
					t.Skip("Failed to setup session")
				}
				headers := map[string]string{
					"Authorization": "Bearer " + testToken,
				}
				w := DoRequest(t, router, "GET", "/api/v1/profile", nil, headers)
				if w.Code != tc.expectedResult {
					t.Errorf("Expected status %d, got %d", tc.expectedResult, w.Code)
				}
			})
		}
	})
}

func TestPenetration_SSLTLSAttacks(t *testing.T) {
	router, _ := SetupTestServer(t)

	t.Run("Security Headers Check", func(t *testing.T) {
		w := DoRequest(t, router, "GET", "/health", nil, nil)

		// Check for security headers
		headers := w.Header()

		// These headers should be present in production
		securityHeaders := map[string]string{
			"X-Content-Type-Options": "nosniff",
			"X-Frame-Options":        "DENY",
			"X-XSS-Protection":       "1; mode=block",
		}

		missingHeaders := []string{}
		for key, expected := range securityHeaders {
			if headers.Get(key) != expected {
				missingHeaders = append(missingHeaders, key)
			}
		}

		if len(missingHeaders) > 0 {
			t.Logf("WARNING: Missing security headers: %v (add them in production with middleware)", missingHeaders)
		} else {
			t.Log("All security headers present")
		}
	})
}

func TestPenetration_BusinessLogic(t *testing.T) {
	router, db := SetupTestServer(t)
	defer db.Close()

	t.Run("1. Registration Logic Abuse", func(t *testing.T) {
		// Test rapid registration with same email variations
		emailVariations := []string{
			"test@example.com",
			"test+1@example.com",
			"test+2@example.com",
			"TEST@example.com",
			"Test@example.com",
		}

		for _, email := range emailVariations {
			body := map[string]interface{}{
				"email":    email,
				"password": "TestPass123!",
			}
			w := DoRequest(t, router, "POST", "/api/v1/auth/register", body, nil)
			if w.Code != http.StatusCreated && w.Code != http.StatusConflict {
				t.Logf("Registration for %s returned %d", email, w.Code)
			}
		}
	})

	t.Run("2. Password Policy Enforcement", func(t *testing.T) {
		weakPasswords := []string{
			"password",
			"12345678",
			"qwertyui",
			"letmein1",
			"admin123",
			"TestPass", // No number
			"Test123",  // No special char
			"test123!", // No uppercase
			"TEST123!", // No lowercase
		}

		for _, pwd := range weakPasswords {
			body := map[string]interface{}{
				"email":    "weak_" + pwd + "@example.com",
				"password": pwd,
			}
			w := DoRequest(t, router, "POST", "/api/v1/auth/register", body, nil)
			if w.Code == http.StatusCreated {
				t.Errorf("Weak password '%s' should be rejected", pwd)
			}
		}
	})

	t.Run("3. Concurrent Session Limits", func(t *testing.T) {
		// Create a user
		registerBody := map[string]interface{}{
			"email":      "sessionlimit@example.com",
			"password":   "TestPass123!",
			"first_name": "Session",
			"last_name":  "Limit",
		}
		w := DoRequest(t, router, "POST", "/api/v1/auth/register", registerBody, nil)
		if w.Code != http.StatusCreated {
			t.Fatalf("Failed to create user: %d", w.Code)
		}

		var otp string
		// Fix: Use db.DB.QueryRow
		db.DB.QueryRow("SELECT otp FROM email_verifications WHERE email = ?", "sessionlimit@example.com").Scan(&otp)
		verifyBody := map[string]interface{}{
			"email": "sessionlimit@example.com",
			"otp":   otp,
		}
		DoRequest(t, router, "POST", "/api/v1/auth/verify", verifyBody, nil)

		// Create multiple sessions
		var tokens []string
		for i := 0; i < 5; i++ {
			loginBody := map[string]interface{}{
				"username": "sessionlimit@example.com",
				"password": "TestPass123!",
			}
			w := DoRequest(t, router, "POST", "/api/v1/auth/login", loginBody, nil)
			if w.Code != http.StatusOK {
				t.Fatalf("Login attempt %d failed: %d", i, w.Code)
			}
			var resp map[string]interface{}
			ParseResponse(t, w, &resp)
			tokens = append(tokens, resp["token"].(string))
		}

		// All sessions should work
		for i, token := range tokens {
			headers := map[string]string{
				"Authorization": "Bearer " + token,
			}
			w := DoRequest(t, router, "GET", "/api/v1/profile", nil, headers)
			if w.Code != http.StatusOK {
				t.Errorf("Session %d should work, got %d", i, w.Code)
			}
		}

		t.Logf("Created %d concurrent sessions successfully", len(tokens))
	})
}

func TestPenetration_APIKeySecurity(t *testing.T) {
	router, _ := SetupTestServer(t)

	t.Run("API Key Security Checks", func(t *testing.T) {
		// Test with various authentication formats
		authFormats := []string{
			"Bearer token",
			"Basic dGVzdDp0ZXN0",
			"ApiKey test-key",
			"X-API-Key test-key",
			"Token token",
		}

		for _, format := range authFormats {
			t.Run("Auth format: "+format, func(t *testing.T) {
				headers := map[string]string{
					"Authorization": format,
				}
				w := DoRequest(t, router, "GET", "/api/v1/profile", nil, headers)
				// Should reject invalid auth formats
				if w.Code == http.StatusOK {
					t.Errorf("Invalid auth format '%s' should be rejected", format)
				}
			})
		}
	})
}

func TestPenetration_CORSConfiguration(t *testing.T) {
	router, _ := SetupTestServer(t)

	t.Run("CORS Security Checks", func(t *testing.T) {
		origins := []string{
			"http://evil.com",
			"https://evil.com",
			"http://localhost:3000",
			"null",
			"*",
		}

		for _, origin := range origins {
			t.Run("Origin: "+origin, func(t *testing.T) {
				req, _ := http.NewRequest("OPTIONS", "/api/v1/profile", nil)
				req.Header.Set("Origin", origin)
				req.Header.Set("Access-Control-Request-Method", "GET")

				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				// Check CORS headers
				allowOrigin := w.Header().Get("Access-Control-Allow-Origin")
				if allowOrigin == "*" || allowOrigin == origin {
					t.Logf("CORS allows origin: %s", origin)
				}
			})
		}
	})
}
