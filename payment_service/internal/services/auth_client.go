package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type UserInfo struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type AuthClient struct {
	BaseURL string
	Client  *http.Client
}

func NewAuthClient(baseURL string) *AuthClient {
	return &AuthClient{
		BaseURL: baseURL,
		Client:  &http.Client{},
	}
}

func (a *AuthClient) ValidateToken(token string) (*UserInfo, error) {
	url := fmt.Sprintf("%s/api/v1/auth/validate", a.BaseURL)
	body := map[string]string{"token": token}
	jsonBody, _ := json.Marshal(body)

	resp, err := a.Client.Post(url, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to auth service: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth service returned status: %d", resp.StatusCode)
	}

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

	return a.GetUserProfile(token)
}

func (a *AuthClient) GetUserProfile(token string) (*UserInfo, error) {
	url := fmt.Sprintf("%s/api/v1/profile", a.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := a.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user profile: status %d", resp.StatusCode)
	}

	var userInfo UserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, fmt.Errorf("failed to parse user profile: %v", err)
	}

	return &userInfo, nil
}
