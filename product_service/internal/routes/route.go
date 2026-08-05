package routes

import (
	"product_service/internal/config"
	"product_service/internal/database"
	"product_service/internal/elasticsearch"
	"product_service/internal/handlers"
	"product_service/internal/middleware"
	"product_service/internal/rabbitmq"
	"product_service/internal/services"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db *database.Database, cfg *config.Config, rmq *rabbitmq.Client, es *elasticsearch.Client, orderService *services.OrderService) *gin.Engine {
	router := gin.Default()

	// Initialize services
	productService := services.NewProductService(db.DB)

	// Initialize handlers
	productHandler := handlers.NewProductHandler(productService)
	orderHandler := handlers.NewOrderHandler(orderService)
	searchHandler := handlers.NewSearchHandler(es)

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "product-microservice",
			"env":     cfg.AppEnv,
		})
	})

	// Protected routes (authentication required via Auth Service)
	protected := router.Group("/api/v1")
	protected.Use(middleware.AuthMiddleware(cfg)) 
	{
		// Product routes
		protected.POST("/products", productHandler.CreateProduct)
		protected.GET("/products", productHandler.GetProducts)
		protected.GET("/products/:id", productHandler.GetProduct)
		protected.PUT("/products/:id", productHandler.UpdateProduct)
		protected.DELETE("/products/:id", productHandler.DeleteProduct)

		// Order routes (if product service handles orders)
		protected.POST("/orders", orderHandler.CreateOrder)
		protected.GET("/orders", orderHandler.GetOrders)
		protected.GET("/orders/:id", orderHandler.GetOrder)
		protected.PUT("/orders/:id/status", orderHandler.UpdateOrderStatus)

		// Search routes
		protected.GET("/search/products", searchHandler.SearchProducts)
		protected.GET("/search/orders", searchHandler.SearchOrders)
	}

	return router
}
