package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"product_service/internal/config"
	"product_service/internal/services"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware validates JWT token by calling Auth Service
func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
			c.Abort()
			return
		}

		// Call Auth Service to validate token
		userInfo, err := validateTokenWithAuthService(cfg.AuthServiceURL, tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token: " + err.Error()})
			c.Abort()
			return
		}

		// Set user info in context
		c.Set("user_id", userInfo.ID)
		c.Set("email", userInfo.Email)
		c.Set("role", userInfo.Role)

		c.Next()
	}
}

func validateTokenWithAuthService(authServiceURL, token string) (*services.UserInfo, error) {
	// Prepare request to auth service
	url := fmt.Sprintf("%s/api/v1/auth/validate", authServiceURL)
	body := map[string]string{"token": token}
	jsonBody, _ := json.Marshal(body)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to auth service: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth service returned status: %d", resp.StatusCode)
	}

	// Parse response
	var result struct {
		Valid  bool  `json:"valid"`
		UserID int64 `json:"user_id"`
	}
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	if !result.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	// Get user profile from auth service
	userInfo, err := getUserProfileFromAuthService(authServiceURL, token)
	if err != nil {
		return nil, err
	}

	return userInfo, nil
}

func getUserProfileFromAuthService(authServiceURL, token string) (*services.UserInfo, error) {
	url := fmt.Sprintf("%s/api/v1/profile", authServiceURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user profile: status %d", resp.StatusCode)
	}

	var userInfo services.UserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, fmt.Errorf("failed to parse user profile: %v", err)
	}

	return &userInfo, nil
}
