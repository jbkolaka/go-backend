package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"authentication_service/internal/email"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	DB               *sql.DB
	JWTService       *JWTService
	EmailService     *email.Service
	SessionSvc       *SessionService
	VerificationSvc  *VerificationService
	PasswordResetSvc *PasswordResetService
}

func NewAuthService(db *sql.DB) *AuthService {
	emailService := email.NewService()
	return &AuthService{
		DB:               db,
		JWTService:       NewJWTService(nil),
		EmailService:     emailService,
		SessionSvc:       NewSessionService(db),
		VerificationSvc:  NewVerificationService(db, emailService),
		PasswordResetSvc: NewPasswordResetService(db, emailService),
	}
}

func hashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %v", err)
	}
	return string(hashed), nil
}

func checkPassword(hashed, plain string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(plain))
	if err != nil {
		return errors.New("invalid password")
	}
	return nil
}

// RegisterUser - REST method
func (s *AuthService) RegisterUser(email, password, firstName, lastName, number, role, avatar string) (int64, string, error) {
	log.Printf("RegisterUser called with email: %s", email)

	if err := ValidateEmail(email); err != nil {
		return 0, "", err
	}
	if err := ValidatePassword(password); err != nil {
		return 0, "", err
	}

	var existingID int64
	err := s.DB.QueryRow("SELECT id FROM users WHERE email = ?", strings.ToLower(email)).Scan(&existingID)
	if err == nil {
		return 0, "", errors.New("email already registered")
	} else if err != sql.ErrNoRows {
		return 0, "", fmt.Errorf("database error: %v", err)
	}

	hashedPassword, err := hashPassword(password)
	if err != nil {
		return 0, "", errors.New("failed to process password")
	}

	tx, err := s.DB.Begin()
	if err != nil {
		return 0, "", fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	now := time.Now()
	result, err := tx.Exec(
		`INSERT INTO users (email, first_name, last_name, phone_number, password, role, avatar, is_verified, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		strings.ToLower(email), firstName, lastName, number, hashedPassword, role, avatar, 0, now, now)
	if err != nil {
		return 0, "", fmt.Errorf("failed to insert user: %v", err)
	}

	userID, err := result.LastInsertId()
	if err != nil {
		return 0, "", fmt.Errorf("failed to get user ID: %v", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, "", fmt.Errorf("failed to commit transaction: %v", err)
	}

	ctx := context.Background()
	otp, err := email.GenerateOTP()
	if err != nil {
		log.Printf("Failed to generate OTP: %v", err)
	} else {
		if err := s.VerificationSvc.StoreOTP(ctx, userID, email, otp); err != nil {
			log.Printf("Failed to store OTP: %v", err)
		} else {
			if err := s.EmailService.SendVerificationEmail(email, otp); err != nil {
				log.Printf("Failed to send verification email: %v", err)
			}
		}
	}

	return userID, "User registered. Please verify your email with the OTP sent to your email.", nil
}

// VerifyEmail - REST method
func (s *AuthService) VerifyEmail(email, otp string) (bool, string, string, string, error) {
	log.Printf("VerifyEmail called for email: %s", email)

	if email == "" || otp == "" {
		return false, "", "", "", errors.New("email and OTP are required")
	}

	ctx := context.Background()
	userID, err := s.VerificationSvc.VerifyOTP(ctx, email, otp)
	if err != nil {
		return false, "", "", "", err
	}

	if err := s.VerificationSvc.MarkVerified(ctx, userID); err != nil {
		return false, "", "", "", err
	}

	var emailAddr, firstName string
	s.DB.QueryRow("SELECT email, first_name FROM users WHERE id = ?", userID).Scan(&emailAddr, &firstName)
	if err == nil {
		s.EmailService.SendWelcomeEmail(emailAddr, firstName)
	}

	accessToken, refreshToken, err := s.JWTService.GenerateTokens(userID, emailAddr, "user")
	if err != nil {
		return true, "Email verified successfully. Please login.", "", "", nil
	}

	return true, "Email verified successfully", accessToken, refreshToken, nil
}

// ResendVerificationOTP - REST method
func (s *AuthService) ResendVerificationOTP(email string) error {
	log.Printf("ResendVerificationOTP called for email: %s", email)

	if email == "" {
		return errors.New("email is required")
	}

	ctx := context.Background()
	otp, err := s.VerificationSvc.ResendOTP(ctx, email)
	if err != nil {
		return err
	}

	if err := s.EmailService.SendVerificationEmail(email, otp); err != nil {
		log.Printf("Failed to send verification email: %v", err)
	}

	return nil
}

// ForgotPassword - REST method
func (s *AuthService) ForgotPassword(email string) error {
	log.Printf("ForgotPassword called for email: %s", email)

	if email == "" {
		return errors.New("email is required")
	}

	ctx := context.Background()
	otp, err := s.PasswordResetSvc.CreateRequest(ctx, email)
	if err != nil {
		// Don't reveal if user exists or not for security
		return nil
	}

	if err := s.EmailService.SendPasswordResetEmail(email, otp); err != nil {
		log.Printf("Failed to send password reset email: %v", err)
	}

	return nil
}

// ResetPassword - REST method
func (s *AuthService) ResetPassword(email, otp, newPassword string) error {
	log.Printf("ResetPassword called for email: %s", email)

	if email == "" || otp == "" || newPassword == "" {
		return errors.New("email, OTP, and new password are required")
	}

	if err := ValidatePassword(newPassword); err != nil {
		return err
	}

	ctx := context.Background()
	userID, err := s.PasswordResetSvc.ValidateOTP(ctx, email, otp)
	if err != nil {
		return err
	}

	if err := s.PasswordResetSvc.ResetPassword(ctx, userID, newPassword); err != nil {
		return err
	}

	var emailAddr string
	s.DB.QueryRow("SELECT email FROM users WHERE id = ?", userID).Scan(&emailAddr)
	if err == nil {
		s.EmailService.SendPasswordChangedEmail(emailAddr)
	}

	return nil
}

// LoginUser - REST method
func (s *AuthService) LoginUser(username, password string) (string, string, int64, error) {
	log.Printf("LoginUser called for username: %s", username)

	if username == "" || password == "" {
		return "", "", 0, errors.New("username and password cannot be empty")
	}

	var storedPassword, email, role string
	var userID int64
	var isVerified bool

	err := s.DB.QueryRow(
		"SELECT id, email, password, role, is_verified FROM users WHERE email = ?",
		strings.ToLower(username)).Scan(&userID, &email, &storedPassword, &role, &isVerified)

	if err == sql.ErrNoRows {
		return "", "", 0, errors.New("invalid email/username or password")
	}
	if err != nil {
		return "", "", 0, fmt.Errorf("database error: %v", err)
	}
	if !isVerified {
		return "", "", 0, errors.New("email not verified. Please verify your email first")
	}
	if err := checkPassword(storedPassword, password); err != nil {
		return "", "", 0, errors.New("invalid email/username or password")
	}

	accessToken, refreshToken, err := s.JWTService.GenerateTokens(userID, email, role)
	if err != nil {
		return "", "", 0, errors.New("failed to generate authentication tokens")
	}

	refreshExpiry := time.Now().Add(s.JWTService.config.RefreshExpiry)
	ctx := context.Background()
	if err := s.SessionSvc.Create(ctx, userID, refreshToken, refreshExpiry); err != nil {
		log.Printf("Failed to create session: %v", err)
	}

	return accessToken, refreshToken, userID, nil
}

// ValidateToken - REST method
func (s *AuthService) ValidateToken(token string) (bool, int64, error) {
	log.Printf("ValidateToken called")

	if token == "" {
		return false, 0, nil
	}

	claims, err := s.JWTService.ValidateAccessToken(token)
	if err != nil {
		return false, 0, nil
	}

	return true, claims.UserID, nil
}

// RefreshToken - REST method
func (s *AuthService) RefreshToken(refreshToken string) (string, string, error) {
	log.Printf("RefreshToken called")

	if refreshToken == "" {
		return "", "", errors.New("refresh token is required")
	}

	ctx := context.Background()
	valid, err := s.SessionSvc.Validate(ctx, refreshToken)
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}
	if !valid {
		return "", "", errors.New("invalid refresh token")
	}

	claims, err := s.JWTService.ValidateRefreshToken(refreshToken)
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}

	if err := s.SessionSvc.Delete(ctx, refreshToken); err != nil {
		log.Printf("Failed to delete old session: %v", err)
	}

	newAccessToken, newRefreshToken, err := s.JWTService.GenerateTokens(claims.UserID, claims.Email, claims.Role)
	if err != nil {
		return "", "", errors.New("failed to generate new tokens")
	}

	refreshExpiry := time.Now().Add(s.JWTService.config.RefreshExpiry)
	if err := s.SessionSvc.Create(ctx, claims.UserID, newRefreshToken, refreshExpiry); err != nil {
		log.Printf("Failed to create new session: %v", err)
	}

	return newAccessToken, newRefreshToken, nil
}

// Logout - REST method
func (s *AuthService) Logout(token string) error {
	log.Printf("Logout called")

	if token == "" {
		return errors.New("token is required")
	}

	ctx := context.Background()
	if err := s.SessionSvc.Delete(ctx, token); err != nil {
		return errors.New("failed to logout")
	}

	return nil
}
