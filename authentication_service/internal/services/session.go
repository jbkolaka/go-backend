package services

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
)

type SessionService struct {
	DB *sql.DB
}

func NewSessionService(db *sql.DB) *SessionService {
	return &SessionService{DB: db}
}

func (s *SessionService) Create(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	_, err := s.DB.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", userID)
	if err != nil {
		log.Printf("Failed to delete existing sessions: %v", err)
	}
	_, err = s.DB.ExecContext(ctx,
		"INSERT INTO sessions (user_id, token, expires_at, created_at) VALUES (?, ?, ?, ?)",
		userID, token, expiresAt, time.Now())
	if err != nil {
		return fmt.Errorf("failed to create session: %v", err)
	}
	return nil
}

func (s *SessionService) Validate(ctx context.Context, token string) (bool, error) {
	var userID int64
	var expiresAt time.Time
	err := s.DB.QueryRowContext(ctx, "SELECT user_id, expires_at FROM sessions WHERE token = ?", token).
		Scan(&userID, &expiresAt)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("database error: %v", err)
	}
	if expiresAt.Before(time.Now()) {
		s.DB.ExecContext(ctx, "DELETE FROM sessions WHERE token = ?", token)
		return false, nil
	}
	return true, nil
}

func (s *SessionService) Delete(ctx context.Context, token string) error {
	_, err := s.DB.ExecContext(ctx, "DELETE FROM sessions WHERE token = ?", token)
	if err != nil {
		return fmt.Errorf("failed to delete session: %v", err)
	}
	return nil
}
