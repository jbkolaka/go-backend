package main

import (
	"log"

	"authentication_service/internal/config"
	"authentication_service/internal/database"
	"authentication_service/internal/routes"
)

func main() {
	log.Println("Starting authentication REST API")

	cfg := config.LoadConfig()
	log.Printf("Loaded configuration: AppEnv=%s, Port=%s", cfg.AppEnv, cfg.Port)

	db, err := database.NewSQLiteDB(cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	router := routes.SetupRouter(db, cfg)

	log.Printf("Server running on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
