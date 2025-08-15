package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/kheav-kienghok/task_board/config"
	"github.com/kheav-kienghok/task_board/internal/database"
	"github.com/kheav-kienghok/task_board/internal/routes"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Set Gin mode
	gin.SetMode(cfg.GinMode)

	// Initialize database
	if err := database.InitDB(cfg.DatabaseURL); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB()

	// Setup router
	router := routes.SetupRouter()

	// Start server
	log.Printf("Starting server on port %s", cfg.Port)
	if err := router.Run(fmt.Sprintf(":%s", cfg.Port)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
