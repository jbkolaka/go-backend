package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"payment_service/internal/config"
	"payment_service/internal/consumers"
	"payment_service/internal/database"
	"payment_service/internal/rabbitmq"
	"payment_service/internal/routes"
	"payment_service/internal/services"
)

func main() {
	log.Println("Starting payment microservice")

	cfg := config.LoadConfig()
	log.Printf("Loaded configuration: AppEnv=%s, Port=%s", cfg.AppEnv, cfg.Port)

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

	// Initialize services
	paymentService := services.NewPaymentService(db.DB)

	// Start event consumers
	if rmq != nil {
		consumer := consumers.NewPaymentConsumer(rmq, paymentService)
		consumer.Start()
		defer consumer.Stop()
	}

	router := routes.SetupRouter(db, cfg, rmq)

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
