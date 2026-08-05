package handlers

import (
	"context"
	"log"
	"net/http"
	"time"

	"payment_service/internal/models"
	"payment_service/internal/rabbitmq"
	"payment_service/internal/services"
	"payment_service/shared/events"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	DB       *services.PaymentService
	RabbitMQ *rabbitmq.Client
}

func NewPaymentHandler(db *services.PaymentService, rmq *rabbitmq.Client) *PaymentHandler {
	return &PaymentHandler{
		DB:       db,
		RabbitMQ: rmq,
	}
}

func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
		return
	}

	var req models.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	payment, err := h.DB.CreatePayment(userID.(int64), req.OrderID, req.Amount, req.Currency, req.PaymentMethod)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, models.PaymentResponse{
		PaymentID: payment.ID,
		OrderID:   payment.OrderID,
		UserID:    payment.UserID,
		Amount:    payment.Amount,
		Status:    payment.Status,
		Message:   "Payment created successfully. Please process the payment.",
	})
}

func (h *PaymentHandler) GetPayment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
		return
	}

	paymentID := c.Param("id")
	payment, err := h.DB.GetPayment(paymentID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: err.Error()})
		return
	}

	if payment.UserID != userID.(int64) {
		c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "access denied"})
		return
	}

	c.JSON(http.StatusOK, payment)
}

func (h *PaymentHandler) GetUserPayments(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
		return
	}

	payments, err := h.DB.GetPaymentsByUser(userID.(int64))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, payments)
}

func (h *PaymentHandler) ProcessPayment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
		return
	}

	paymentID := c.Param("id")
	var req models.ProcessPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	payment, err := h.DB.GetPayment(paymentID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: err.Error()})
		return
	}
	if payment.UserID != userID.(int64) {
		c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "access denied"})
		return
	}

	updated, err := h.DB.ProcessPayment(paymentID, req.TransactionID, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	// Publish payment processed event
	if h.RabbitMQ != nil && req.Status == "completed" {
		go func() {
			event := events.PaymentProcessedEvent{
				PaymentID:     updated.ID,
				OrderID:       updated.OrderID,
				UserID:        updated.UserID,
				Amount:        updated.Amount,
				Status:        updated.Status,
				TransactionID: updated.TransactionID,
				Timestamp:     time.Now().Format(time.RFC3339),
			}
			if err := h.RabbitMQ.PublishPaymentEvent(context.Background(), events.PaymentProcessed, event); err != nil {
				log.Printf("Failed to publish payment.processed event: %v", err)
			}
		}()
	}

	c.JSON(http.StatusOK, models.PaymentResponse{
		PaymentID:     updated.ID,
		OrderID:       updated.OrderID,
		UserID:        updated.UserID,
		Amount:        updated.Amount,
		Status:        updated.Status,
		TransactionID: updated.TransactionID,
		Message:       "Payment processed successfully",
	})
}

func (h *PaymentHandler) RefundPayment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
		return
	}

	paymentID := c.Param("id")
	var req models.RefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	payment, err := h.DB.GetPayment(paymentID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: err.Error()})
		return
	}
	if payment.UserID != userID.(int64) {
		c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "access denied"})
		return
	}

	updated, err := h.DB.RefundPayment(paymentID, req.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.PaymentResponse{
		PaymentID: updated.ID,
		OrderID:   updated.OrderID,
		UserID:    updated.UserID,
		Amount:    updated.Amount,
		Status:    updated.Status,
		Message:   "Payment refunded successfully",
	})
}
