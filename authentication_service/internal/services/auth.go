package services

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
	EventService     *EventService
}

func NewAuthService(db *sql.DB, eventService *EventService) *AuthService {
	emailService := email.NewService()
	return &AuthService{
		DB:               db,
		JWTService:       NewJWTService(nil),
		EmailService:     emailService,
		SessionSvc:       NewSessionService(db),
		VerificationSvc:  NewVerificationService(db, emailService),
		PasswordResetSvc: NewPasswordResetService(db, emailService),
		EventService:     eventService,
	}
}

// Helper functions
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

// RegisterUser - POST (create user)
func (s *AuthService) RegisterUser(emailAddr, password, firstName, lastName, number, role, avatar string) (int64, string, error) {
	log.Printf("RegisterUser called with email: %s", emailAddr)

	if err := ValidateEmail(emailAddr); err != nil {
		return 0, "", err
	}
	if err := ValidatePassword(password); err != nil {
		return 0, "", err
	}

	var existingID int64
	err := s.DB.QueryRow("SELECT id FROM users WHERE email = ?", strings.ToLower(emailAddr)).Scan(&existingID)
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
		strings.ToLower(emailAddr), firstName, lastName, number, hashedPassword, role, avatar, 0, now, now)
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
		if err := s.VerificationSvc.StoreOTP(ctx, userID, emailAddr, otp); err != nil {
			log.Printf("Failed to store OTP: %v", err)
		} else {
			if err := s.EmailService.SendVerificationEmail(emailAddr, otp); err != nil {
				log.Printf("Failed to send verification email: %v", err)
			}
		}
	}

	// Publish event
	if s.EventService != nil {
		go func() {
			if err := s.EventService.PublishUserRegistered(context.Background(), userID, emailAddr, firstName, lastName); err != nil {
				log.Printf("Failed to publish user.registered event: %v", err)
			}
		}()
	}

	return userID, "User registered. Please verify your email with the OTP sent to your email.", nil
}

// VerifyEmail - POST (verify email with OTP)
func (s *AuthService) VerifyEmail(emailAddr, otp string) (bool, string, string, string, error) {
	log.Printf("VerifyEmail called for email: %s", emailAddr)

	if emailAddr == "" || otp == "" {
		return false, "", "", "", errors.New("email and OTP are required")
	}

	ctx := context.Background()
	userID, err := s.VerificationSvc.VerifyOTP(ctx, emailAddr, otp)
	if err != nil {
		return false, "", "", "", err
	}

	if err := s.VerificationSvc.MarkVerified(ctx, userID); err != nil {
		return false, "", "", "", err
	}

	var emailAddress, firstName string
	s.DB.QueryRow("SELECT email, first_name FROM users WHERE id = ?", userID).Scan(&emailAddress, &firstName)
	if err == nil {
		s.EmailService.SendWelcomeEmail(emailAddress, firstName)
	}

	// Publish event
	if s.EventService != nil {
		go func() {
			if err := s.EventService.PublishUserVerified(context.Background(), userID, emailAddress); err != nil {
				log.Printf("Failed to publish user.verified event: %v", err)
			}
		}()
	}

	accessToken, refreshToken, err := s.JWTService.GenerateTokens(userID, emailAddress, "user")
	if err != nil {
		return true, "Email verified successfully. Please login.", "", "", nil
	}

	return true, "Email verified successfully", accessToken, refreshToken, nil
}

// ResendVerificationOTP - POST (resend OTP)
func (s *AuthService) ResendVerificationOTP(emailAddr string) error {
	log.Printf("ResendVerificationOTP called for email: %s", emailAddr)

	if emailAddr == "" {
		return errors.New("email is required")
	}

	ctx := context.Background()
	otp, err := s.VerificationSvc.ResendOTP(ctx, emailAddr)
	if err != nil {
		return err
	}

	if err := s.EmailService.SendVerificationEmail(emailAddr, otp); err != nil {
		log.Printf("Failed to send verification email: %v", err)
	}

	return nil
}

// ForgotPassword - POST (request password reset)
func (s *AuthService) ForgotPassword(emailAddr string) error {
	log.Printf("ForgotPassword called for email: %s", emailAddr)

	if emailAddr == "" {
		return errors.New("email is required")
	}

	ctx := context.Background()
	otp, err := s.PasswordResetSvc.CreateRequest(ctx, emailAddr)
	if err != nil {
		// Don't reveal if user exists or not for security
		return nil
	}

	if err := s.EmailService.SendPasswordResetEmail(emailAddr, otp); err != nil {
		log.Printf("Failed to send password reset email: %v", err)
	}

	return nil
}

// ResetPassword - PUT (update password)
func (s *AuthService) ResetPassword(emailAddr, otp, newPassword string) error {
	log.Printf("ResetPassword called for email: %s", emailAddr)

	if emailAddr == "" || otp == "" || newPassword == "" {
		return errors.New("email, OTP, and new password are required")
	}

	if err := ValidatePassword(newPassword); err != nil {
		return err
	}

	ctx := context.Background()
	userID, err := s.PasswordResetSvc.ValidateOTP(ctx, emailAddr, otp)
	if err != nil {
		return err
	}

	if err := s.PasswordResetSvc.ResetPassword(ctx, userID, newPassword); err != nil {
		return err
	}

	var emailAddress string
	s.DB.QueryRow("SELECT email FROM users WHERE id = ?", userID).Scan(&emailAddress)
	if err == nil {
		s.EmailService.SendPasswordChangedEmail(emailAddress)
	}

	return nil
}

// LoginUser - POST (authenticate user)
func (s *AuthService) LoginUser(username, password string) (string, string, int64, error) {
	log.Printf("LoginUser called for username: %s", username)

	if username == "" || password == "" {
		return "", "", 0, errors.New("username and password cannot be empty")
	}

	var storedPassword, emailAddr, role string
	var userID int64
	var isVerified bool

	err := s.DB.QueryRow(
		"SELECT id, email, password, role, is_verified FROM users WHERE email = ?",
		strings.ToLower(username)).Scan(&userID, &emailAddr, &storedPassword, &role, &isVerified)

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

	// Publish event
	if s.EventService != nil {
		go func() {
			if err := s.EventService.PublishUserLoggedIn(context.Background(), userID, emailAddr); err != nil {
				log.Printf("Failed to publish user.logged_in event: %v", err)
			}
		}()
	}

	accessToken, refreshToken, err := s.JWTService.GenerateTokens(userID, emailAddr, role)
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

// ValidateToken - POST (validate token)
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

// RefreshToken - POST (refresh token)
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

// Logout - POST (logout user)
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
