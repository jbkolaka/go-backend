package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"product_service/internal/config"
	"product_service/internal/consumers"
	"product_service/internal/database"
	"product_service/internal/elasticsearch"
	"product_service/internal/rabbitmq"
	"product_service/internal/routes"
	"product_service/internal/services"
)

func main() {
	log.Println("Starting product microservice")

	cfg := config.LoadConfig()
	log.Printf("Loaded configuration: AppEnv=%s, Port=%s", cfg.AppEnv, cfg.Port)

	// Initialize database
	db, err := database.NewSQLiteDB(cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Initialize RabbitMQ
	rmq, err := rabbitmq.NewClient(&rabbitmq.Config{
		Host:     cfg.RabbitMQ.Host,
		Port:     cfg.RabbitMQ.Port,
		Username: cfg.RabbitMQ.Username,
		Password: cfg.RabbitMQ.Password,
	})
	if err != nil {
		log.Printf("Warning: Failed to connect to RabbitMQ: %v", err)
	} else {
		defer rmq.Close()
	}

	// Initialize ElasticSearch
	es, err := elasticsearch.NewClient(&elasticsearch.Config{
		Hosts: []string{cfg.ElasticSearch.Host},
	})
	if err != nil {
		log.Printf("Warning: Failed to connect to ElasticSearch: %v", err)
	}

	// Initialize services
	productService := services.NewProductService(db.DB)
	orderService := services.NewOrderService(db.DB, productService) // Create order service

	// Start event consumers (pass orderService as third argument)
	if rmq != nil && es != nil {
		consumer := consumers.NewEventConsumer(rmq, es, orderService)
		consumer.Start()
		defer consumer.Stop()
	}

	// Setup routes
	router := routes.SetupRouter(db, cfg, rmq, es, orderService) 

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down gracefully...")
	}()

	log.Printf("Server running on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
