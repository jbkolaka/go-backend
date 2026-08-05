package services

import (
	"database/sql"
	"fmt"
	"time"

	"payment_service/internal/models"

	"github.com/google/uuid"
)

type PaymentService struct {
	DB *sql.DB
}

func NewPaymentService(db *sql.DB) *PaymentService {
	return &PaymentService{DB: db}
}

func (s *PaymentService) CreatePayment(userID, orderID int64, amount float64, currency, paymentMethod string) (*models.Payment, error) {
	paymentID := uuid.New().String()
	now := time.Now()

	query := `INSERT INTO payments (id, order_id, user_id, amount, currency, status, payment_method, created_at, updated_at)
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := s.DB.Exec(query, paymentID, orderID, userID, amount, currency, "pending", paymentMethod, now, now)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment: %v", err)
	}

	return s.GetPayment(paymentID)
}

func (s *PaymentService) GetPayment(paymentID string) (*models.Payment, error) {
	var p models.Payment
	err := s.DB.QueryRow(
		"SELECT id, order_id, user_id, amount, currency, status, transaction_id, payment_method, created_at, updated_at FROM payments WHERE id = ?",
		paymentID,
	).Scan(
		&p.ID, &p.OrderID, &p.UserID, &p.Amount, &p.Currency,
		&p.Status, &p.TransactionID, &p.PaymentMethod, &p.CreatedAt, &p.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("payment not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %v", err)
	}

	return &p, nil
}

func (s *PaymentService) GetPaymentsByUser(userID int64) ([]models.Payment, error) {
	rows, err := s.DB.Query(
		"SELECT id, order_id, user_id, amount, currency, status, transaction_id, payment_method, created_at, updated_at FROM payments WHERE user_id = ? ORDER BY created_at DESC",
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments: %v", err)
	}
	defer rows.Close()

	var payments []models.Payment
	for rows.Next() {
		var p models.Payment
		err := rows.Scan(
			&p.ID, &p.OrderID, &p.UserID, &p.Amount, &p.Currency,
			&p.Status, &p.TransactionID, &p.PaymentMethod, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan payment: %v", err)
		}
		payments = append(payments, p)
	}

	return payments, nil
}

func (s *PaymentService) ProcessPayment(paymentID, transactionID, status string) (*models.Payment, error) {
	query := `UPDATE payments SET status = ?, transaction_id = ?, updated_at = ? WHERE id = ?`
	_, err := s.DB.Exec(query, status, transactionID, time.Now(), paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to process payment: %v", err)
	}

	return s.GetPayment(paymentID)
}

func (s *PaymentService) RefundPayment(paymentID string, amount float64) (*models.Payment, error) {
	payment, err := s.GetPayment(paymentID)
	if err != nil {
		return nil, err
	}

	if payment.Status != "completed" {
		return nil, fmt.Errorf("only completed payments can be refunded")
	}

	if amount > payment.Amount {
		return nil, fmt.Errorf("refund amount cannot exceed payment amount")
	}

	query := `UPDATE payments SET status = ?, updated_at = ? WHERE id = ?`
	_, err = s.DB.Exec(query, "refunded", time.Now(), paymentID)
	if err != nil {
		return nil, fmt.Errorf("failed to refund payment: %v", err)
	}

	return s.GetPayment(paymentID)
}

func (s *PaymentService) GetPaymentByOrder(orderID int64) (*models.Payment, error) {
	var p models.Payment
	err := s.DB.QueryRow(
		"SELECT id, order_id, user_id, amount, currency, status, transaction_id, payment_method, created_at, updated_at FROM payments WHERE order_id = ?",
		orderID,
	).Scan(
		&p.ID, &p.OrderID, &p.UserID, &p.Amount, &p.Currency,
		&p.Status, &p.TransactionID, &p.PaymentMethod, &p.CreatedAt, &p.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("payment not found for order")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %v", err)
	}

	return &p, nil
}
