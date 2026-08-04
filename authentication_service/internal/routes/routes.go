package routes

import (
	"authentication_service/internal/config"
	"authentication_service/internal/database"
	"authentication_service/internal/handlers"
	"authentication_service/internal/middleware"
	service "authentication_service/internal/services"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db *database.Database, cfg *config.Config) *gin.Engine {
	router := gin.Default()

	// Initialize services
	authService := service.NewAuthService(db.DB)
	jwtService := service.NewJWTService(&cfg.JWT)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "auth-microservice",
			"env":     cfg.AppEnv,
		})
	})

	// Public routes (no authentication required)
	auth := router.Group("/api/v1/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/verify", authHandler.VerifyEmail)
		auth.POST("/resend-otp", authHandler.ResendVerificationOTP)
		auth.POST("/login", authHandler.Login)
		auth.POST("/validate", authHandler.ValidateToken)
		auth.POST("/refresh", authHandler.RefreshToken)
		auth.POST("/forgot-password", authHandler.ForgotPassword)
		auth.POST("/reset-password", authHandler.ResetPassword)
	}

	// Protected routes (authentication required)
	protected := router.Group("/api/v1")
	protected.Use(middleware.AuthMiddleware(jwtService))
	{
		protected.POST("/logout", authHandler.Logout)
		protected.GET("/profile", authHandler.Profile)
	}

	// Admin only routes
	admin := protected.Group("/admin")
	admin.Use(middleware.RoleMiddleware("admin"))
	{
		admin.GET("/users", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "Admin only endpoint - list all users",
			})
		})
	}

	return router
}
