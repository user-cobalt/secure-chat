package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/user-cobalt/secure-chat/app/backend/internal/auth"
	"github.com/user-cobalt/secure-chat/app/backend/internal/config"
	"github.com/user-cobalt/secure-chat/app/backend/internal/db"
	"github.com/user-cobalt/secure-chat/app/backend/internal/handlers"
)

func main() {
	cfg := config.Load()

	database, err := db.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer database.Close()

	router := gin.Default()

	healthHandler := handlers.NewHealthHandler(database)
	healthHandler.RegisterRoutes(router)

	passwordHasher := auth.NewPasswordHasher()
	authHandler := handlers.NewAuthHandler(database, passwordHasher)
	authHandler.RegisterRoutes(router)

	log.Printf("server listening on %s", cfg.Addr)
	if err := router.Run(cfg.Addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
