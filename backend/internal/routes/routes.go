package routes

import (
	"orthovision-backend/internal/handlers"
	"orthovision-backend/internal/services"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	// Health Check
	api.Get("/health", handlers.HealthCheck)

	// Auth routes (Fase 3.1)
	auth := api.Group("/auth")
	auth.Post("/login", handlers.LoginStub)
	auth.Get("/me", handlers.GetProfileStub)

	// Patients & Medical Records routes (Fase 3.2)
	patients := api.Group("/patients")
	patients.Get("/", handlers.ListPatientsStub)
	patients.Post("/", handlers.CreatePatientStub)
	patients.Get("/:id", handlers.GetPatientStub)

	// MRI Scans & Presigned URL Uploads (Fase 3.3)
	scans := api.Group("/scans")
	scans.Post("/presigned-url", handlers.GetPresignedURLStub)
	scans.Post("/enqueue", handlers.EnqueueScanStub)
	scans.Get("/:id", handlers.GetScanStatusStub)

	// Real-Time WebSocket for analysis updates (Fase 3.4)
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
