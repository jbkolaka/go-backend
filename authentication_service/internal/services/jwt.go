package services

import (
	"errors"
	"fmt"
	"time"

	"authentication_service/internal/config"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
)

type CustomClaims struct {
	UserID    int64     `json:"user_id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	TokenID   string    `json:"token_id"`
	TokenType TokenType `json:"token_type"`
	jwt.RegisteredClaims
}

type JWTService struct {
	config *config.JWTConfig
}

func NewJWTService(jwtConfig *config.JWTConfig) *JWTService {
	if jwtConfig == nil {
		jwtConfig = &config.JWTConfig{
			SecretKey:     "your-super-secret-key-change-in-production",
			AccessExpiry:  24 * time.Hour,
			RefreshExpiry: 168 * time.Hour,
			Issuer:        "auth-microservice",
		}
	}
	return &JWTService{config: jwtConfig}
}

func (j *JWTService) GenerateTokens(userID int64, email, role string) (accessToken, refreshToken string, err error) {
	accessToken, err = j.generateToken(userID, email, role, AccessToken, j.config.AccessExpiry)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate access token: %v", err)
	}
	refreshToken, err = j.generateToken(userID, email, role, RefreshToken, j.config.RefreshExpiry)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate refresh token: %v", err)
	}
	return accessToken, refreshToken, nil
}

func (j *JWTService) generateToken(userID int64, email, role string, tokenType TokenType, expiry time.Duration) (string, error) {
	now := time.Now()
	tokenID := uuid.New().String()

	claims := CustomClaims{
		UserID:    userID,
		Email:     email,
		Role:      role,
		TokenID:   tokenID,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.config.Issuer,
			Subject:   fmt.Sprintf("%d", userID),
			Audience:  []string{"auth-service"},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(expiry)),
			NotBefore: jwt.NewNumericDate(now),
			ID:        tokenID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(j.config.SecretKey))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %v", err)
	}
	return tokenString, nil
}

func (j *JWTService) ValidateToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(j.config.SecretKey), nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %v", err)
	}
	claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	if claims.TokenID == "" {
		return nil, errors.New("missing token ID")
	}
	return claims, nil
}

func (j *JWTService) ValidateAccessToken(tokenString string) (*CustomClaims, error) {
	claims, err := j.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.TokenType != AccessToken {
		return nil, errors.New("invalid token type: expected access token")
	}
	return claims, nil
}

func (j *JWTService) ValidateRefreshToken(tokenString string) (*CustomClaims, error) {
	claims, err := j.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.TokenType != RefreshToken {
		return nil, errors.New("invalid token type: expected refresh token")
	}
	return claims, nil
}

func (j *JWTService) RefreshAccessToken(refreshTokenString string) (string, error) {
	claims, err := j.ValidateRefreshToken(refreshTokenString)
	if err != nil {
		return "", fmt.Errorf("invalid refresh token: %v", err)
	}
	accessToken, err := j.generateToken(claims.UserID, claims.Email, claims.Role, AccessToken, j.config.AccessExpiry)
	if err != nil {
		return "", fmt.Errorf("failed to generate new access token: %v", err)
	}
	return accessToken, nil
}
