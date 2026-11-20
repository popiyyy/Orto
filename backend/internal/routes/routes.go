package routes

import (
	"orthovision-backend/internal/handlers"
	"orthovision-backend/internal/middleware"
	"orthovision-backend/internal/services"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	// Health Check
	api.Get("/health", handlers.HealthCheck)

	// Auth routes (Public & Protected)
	auth := api.Group("/auth")
	auth.Post("/login", handlers.Login)
	auth.Get("/me", middleware.Protected(), handlers.GetProfile)

	// Patients routes (Protected)
	patients := api.Group("/patients", middleware.Protected())
	patients.Get("/", handlers.ListPatients)
	patients.Post("/", handlers.CreatePatient)
	patients.Get("/:id", handlers.GetPatient)

	// MRI Scans routes (Protected)
	scans := api.Group("/scans", middleware.Protected())
	scans.Post("/presigned-url", handlers.GetPresignedURL)
	scans.Post("/enqueue", handlers.EnqueueScan)
	scans.Get("/:id", handlers.GetScanStatus)
	scans.Post("/:id/approve", handlers.ApproveReport)

	// Internal Webhook untuk Service AI
	api.Post("/internal/ai-callback", handlers.ReceiveAIResults)

	// Real-Time WebSocket untuk monitoring proses AI
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	app.Get("/ws/status", websocket.New(func(c *websocket.Conn) {
		services.WSHub.RegisterClient(c)
		defer services.WSHub.UnregisterClient(c)

		for {
			_, _, err := c.ReadMessage()
			if err != nil {
				break
			}
		}
	}))
}
