package services

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"authentication_service/internal/email"
)

type PasswordResetService struct {
	DB           *sql.DB
	EmailService *email.Service
}

func NewPasswordResetService(db *sql.DB, emailService *email.Service) *PasswordResetService {
	return &PasswordResetService{
		DB:           db,
		EmailService: emailService,
	}
}

// CreateRequest creates a password reset request
func (p *PasswordResetService) CreateRequest(ctx context.Context, emailAddr string) (string, error) {
	var userID int64
	var isVerified bool
	err := p.DB.QueryRowContext(ctx, "SELECT id, is_verified FROM users WHERE email = ?", strings.ToLower(emailAddr)).
		Scan(&userID, &isVerified)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("user not found")
	}
	if err != nil {
		return "", fmt.Errorf("database error: %v", err)
	}
	if !isVerified {
		return "", fmt.Errorf("email not verified")
	}
	otp, err := email.GenerateOTP()
	if err != nil {
		return "", fmt.Errorf("failed to generate OTP: %v", err)
	}
	otpExpiry := time.Now().Add(15 * time.Minute)
	_, err = p.DB.ExecContext(ctx, "DELETE FROM password_resets WHERE user_id = ?", userID)
	if err != nil {
		return "", err
	}
	_, err = p.DB.ExecContext(ctx,
		"INSERT INTO password_resets (user_id, email, otp, otp_expires_at, created_at) VALUES (?, ?, ?, ?, ?)",
		userID, strings.ToLower(emailAddr), otp, otpExpiry, time.Now())
	if err != nil {
		return "", fmt.Errorf("failed to store reset request: %v", err)
	}
	return otp, nil
}

// ValidateOTP validates the reset OTP
func (p *PasswordResetService) ValidateOTP(ctx context.Context, emailAddr, otp string) (int64, error) {
	var userID int64
	var storedOTP string
	var otpExpiresAt time.Time
	var used bool

	err := p.DB.QueryRowContext(ctx,
		"SELECT user_id, otp, otp_expires_at, used FROM password_resets WHERE email = ? AND used = 0 ORDER BY created_at DESC LIMIT 1",
		strings.ToLower(emailAddr)).Scan(&userID, &storedOTP, &otpExpiresAt, &used)

	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("no password reset request found")
	}
	if err != nil {
		return 0, fmt.Errorf("database error: %v", err)
	}
	if used {
		return 0, fmt.Errorf("OTP already used")
	}
	if time.Now().After(otpExpiresAt) {
		return 0, fmt.Errorf("OTP has expired")
	}
	if storedOTP != otp {
		return 0, fmt.Errorf("invalid OTP")
	}
	return userID, nil
}

// ResetPassword updates the user's password
func (p *PasswordResetService) ResetPassword(ctx context.Context, userID int64, newPassword string) error {
	hashedPassword, err := hashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %v", err)
	}
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, "UPDATE password_resets SET used = 1 WHERE user_id = ?", userID)
	if err != nil {
		return fmt.Errorf("failed to mark reset as used: %v", err)
	}
	_, err = tx.ExecContext(ctx, "UPDATE users SET password = ?, updated_at = ? WHERE id = ?",
		hashedPassword, time.Now(), userID)
	if err != nil {
		return fmt.Errorf("failed to update password: %v", err)
	}
	return tx.Commit()
}

// StoreOTP stores a password reset OTP (alias for CreateRequest)
func (p *PasswordResetService) StoreOTP(ctx context.Context, userID int64, emailAddr, otp string) error {
	otpExpiry := time.Now().Add(15 * time.Minute)
	_, err := p.DB.ExecContext(ctx, "DELETE FROM password_resets WHERE user_id = ?", userID)
	if err != nil {
		return err
	}
	_, err = p.DB.ExecContext(ctx,
		"INSERT INTO password_resets (user_id, email, otp, otp_expires_at, created_at) VALUES (?, ?, ?, ?, ?)",
		userID, strings.ToLower(emailAddr), otp, otpExpiry, time.Now())
	return err
}

// VerifyOTP verifies a password reset OTP
func (p *PasswordResetService) VerifyOTP(ctx context.Context, emailAddr, otp string) (int64, error) {
	return p.ValidateOTP(ctx, emailAddr, otp)
}

// DeleteOTP deletes a used OTP
func (p *PasswordResetService) DeleteOTP(ctx context.Context, emailAddr string) error {
	_, err := p.DB.ExecContext(ctx, "DELETE FROM password_resets WHERE email = ?", strings.ToLower(emailAddr))
	return err
}
