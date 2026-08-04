package services

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"authentication_service/internal/email"
)

type VerificationService struct {
	DB           *sql.DB
	EmailService *email.Service
}

func NewVerificationService(db *sql.DB, emailService *email.Service) *VerificationService {
	return &VerificationService{
		DB:           db,
		EmailService: emailService,
	}
}

func (v *VerificationService) StoreOTP(ctx context.Context, userID int64, emailAddr, otp string) error {
	otpExpiry := time.Now().Add(15 * time.Minute)
	_, err := v.DB.ExecContext(ctx, "DELETE FROM email_verifications WHERE user_id = ?", userID)
	if err != nil {
		return err
	}
	_, err = v.DB.ExecContext(ctx,
		"INSERT INTO email_verifications (user_id, email, otp, otp_expires_at, created_at) VALUES (?, ?, ?, ?, ?)",
		userID, strings.ToLower(emailAddr), otp, otpExpiry, time.Now())
	return err
}

func (v *VerificationService) VerifyOTP(ctx context.Context, emailAddr, otp string) (int64, error) {
	var userID int64
	var storedOTP string
	var otpExpiresAt time.Time
	var verified bool

	err := v.DB.QueryRowContext(ctx,
		"SELECT user_id, otp, otp_expires_at, verified FROM email_verifications WHERE email = ? AND verified = 0 ORDER BY created_at DESC LIMIT 1",
		strings.ToLower(emailAddr)).Scan(&userID, &storedOTP, &otpExpiresAt, &verified)

	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("no verification request found")
	}
	if err != nil {
		return 0, fmt.Errorf("database error: %v", err)
	}
	if verified {
		return 0, fmt.Errorf("email already verified")
	}
	if time.Now().After(otpExpiresAt) {
		return 0, fmt.Errorf("OTP has expired")
	}
	if storedOTP != otp {
		return 0, fmt.Errorf("invalid OTP")
	}
	return userID, nil
}

func (v *VerificationService) MarkVerified(ctx context.Context, userID int64) error {
	tx, err := v.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, "UPDATE email_verifications SET verified = 1 WHERE user_id = ?", userID)
	if err != nil {
		return fmt.Errorf("failed to update verification: %v", err)
	}
	_, err = tx.ExecContext(ctx, "UPDATE users SET is_verified = 1, updated_at = ? WHERE id = ?", time.Now(), userID)
	if err != nil {
		return fmt.Errorf("failed to update user: %v", err)
	}
	return tx.Commit()
}

func (v *VerificationService) ResendOTP(ctx context.Context, emailAddr string) (string, error) {
	var userID int64
	var isVerified bool
	err := v.DB.QueryRowContext(ctx, "SELECT id, is_verified FROM users WHERE email = ?", strings.ToLower(emailAddr)).
		Scan(&userID, &isVerified)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("user not found")
	}
	if err != nil {
		return "", fmt.Errorf("database error: %v", err)
	}
	if isVerified {
		return "", fmt.Errorf("email already verified")
	}
	otp, err := email.GenerateOTP()
	if err != nil {
		return "", fmt.Errorf("failed to generate OTP: %v", err)
	}
	if err := v.StoreOTP(ctx, userID, emailAddr, otp); err != nil {
		return "", fmt.Errorf("failed to store OTP: %v", err)
	}
	return otp, nil
}
