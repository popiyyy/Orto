package handlers

import (
	"github.com/gofiber/fiber/v2"
)

// HealthCheck provides API status
func HealthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "ok",
		"message": "OrthoVision AI Core Backend is running",
	})
}

// Auth Stubs
func LoginStub(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"token": "stub-jwt-token", "role": "dokter"})
}

func GetProfileStub(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"id": "usr-1", "name": "Dr. Ortho", "role": "dokter", "nip": "19800101"})
}

// Patient Stubs
func ListPatientsStub(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"patients": []string{}})
}

func CreatePatientStub(c *fiber.Ctx) error {
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Patient created"})
}

func GetPatientStub(c *fiber.Ctx) error {
	id := c.Params("id")
	return c.JSON(fiber.Map{"id": id, "name": "Pasien Contoh"})
}

// Scan Stubs
func GetPresignedURLStub(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"upload_url": "https://storage.orthovision.ai/upload-stub",
		"file_key":   "raw-mri/sample.dcm",
	})
}

func EnqueueScanStub(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "Menunggu",
		"scan_id": "scan-1234",
		"message": "Enqueued to Redis worker",
	})
}

func GetScanStatusStub(c *fiber.Ctx) error {
	id := c.Params("id")
	return c.JSON(fiber.Map{
		"id":     id,
		"status": "Diproses",
		"triage": "Kuning",
	})
}
