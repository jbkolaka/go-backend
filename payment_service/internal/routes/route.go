package routes

import (
	"payment_service/internal/config"
	"payment_service/internal/database"
	"payment_service/internal/handlers"
	"payment_service/internal/middleware"
	"payment_service/internal/rabbitmq"
	"payment_service/internal/services"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db *database.Database, cfg *config.Config, rmq *rabbitmq.Client) *gin.Engine {
	router := gin.Default()

	// Initialize services
	authClient := services.NewAuthClient(cfg.AuthServiceURL)
	paymentService := services.NewPaymentService(db.DB)

	// Initialize handlers
	paymentHandler := handlers.NewPaymentHandler(paymentService, rmq)

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "payment-microservice",
			"env":     cfg.AppEnv,
		})
	})

	// Protected routes
	protected := router.Group("/api/v1")
	protected.Use(middleware.AuthMiddleware(authClient))
	{
		protected.POST("/payments", paymentHandler.CreatePayment)
		protected.GET("/payments", paymentHandler.GetUserPayments)
		protected.GET("/payments/:id", paymentHandler.GetPayment)
		protected.PUT("/payments/:id/process", paymentHandler.ProcessPayment)
		protected.POST("/payments/:id/refund", paymentHandler.RefundPayment)
	}

	return router
}
