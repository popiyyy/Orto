package main

import (
	"log"

	"orthovision-backend/internal/config"
	"orthovision-backend/internal/database"
	"orthovision-backend/internal/routes"
	"orthovision-backend/internal/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg := config.LoadConfig()

	// Initialize DB (PostgreSQL / Supabase)
	database.ConnectDB(cfg)

	// Initialize Redis connection
	services.ConnectRedis(cfg)

	// Start WebSocket Hub in background goroutine
	go services.WSHub.Run()

	// Initialize Fiber App
	app := fiber.New(fiber.Config{
		AppName: "OrthoVision AI - Core Backend API",
	})

	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// Register routes
	routes.SetupRoutes(app)

	log.Printf("Server listening on port %s...", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}
