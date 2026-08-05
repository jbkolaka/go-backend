package routes

import (
	"authentication_service/internal/config"
	"authentication_service/internal/database"
	"authentication_service/internal/handlers"
	"authentication_service/internal/middleware"
	"authentication_service/internal/rabbitmq"
	"authentication_service/internal/services"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db *database.Database, cfg *config.Config, rmq *rabbitmq.Client) *gin.Engine {
	router := gin.Default()

	var eventService *services.EventService
	if rmq != nil {
		eventService = services.NewEventService(rmq)
	}
	authService := services.NewAuthService(db.DB, eventService)
	jwtService := services.NewJWTService(&cfg.JWT)

	authHandler := handlers.NewAuthHandler(authService)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "auth-microservice",
			"env":     cfg.AppEnv,
		})
	})

	auth := router.Group("/api/v1/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/verify", authHandler.VerifyEmail)
		auth.POST("/resend-otp", authHandler.ResendVerificationOTP)
		auth.POST("/login", authHandler.Login)
		auth.POST("/validate", authHandler.ValidateToken)
		auth.POST("/refresh", authHandler.RefreshToken)
		auth.POST("/forgot-password", authHandler.ForgotPassword)
		auth.PUT("/reset-password", authHandler.ResetPassword)
	}

	protected := router.Group("/api/v1")
	protected.Use(middleware.AuthMiddleware(jwtService))
	{
		protected.POST("/logout", authHandler.Logout)
		protected.GET("/profile", authHandler.Profile)
		protected.PUT("/profile", authHandler.UpdateProfile)
	}

	return router
}
