package handlers

import (
	"encoding/json"
	"fmt"
	"time"

	"orthovision-backend/internal/database"
	"orthovision-backend/internal/middleware"
	"orthovision-backend/internal/models"
	"orthovision-backend/internal/services"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/datatypes"
)

// HealthCheck provides API status
func HealthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "ok",
		"message": "OrthoVision AI Core Backend is running",
		"time": time.Now().Format(time.RFC3339),
	})
}

// Auth Stubs
type LoginRequest struct {
	Email 		string `json:"email"`
	Password 	string `json:"password"`
}

// Login
func Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format request tidak valid"})
	}

	var user models.User
	if err := database.DB.Where("email = ?", req.Email).First(&user).Error; err != nil { 
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Email atau password salah"})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Email atau password salah"})
	}

	// JWT Token 
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": 	user.ID,
		"role":		user.Role,
		"exp":		time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(middleware.JWTSecret)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal membuat token"})
	}
	return c.JSON(fiber.Map{
		"token": tokenString,
		"user": fiber.Map{
			"id": 			user.ID,
			"full_name": 	user.FullName,
			"role":			user.Role,
			"email":		user.Email,
		},
	})
}

func GetProfile(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var user models.User
	if err := database.DB.First(&user, "id = ?", userID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User tidak ditemukan"})
	}

	return c.JSON(user)
}

// Patient
func ListPatients(c *fiber.Ctx) error {
	var patients []models.Patient
	query := database.DB.Order("created_at desc")

	if search := c.Query("search"); search != "" {
		query = query.Where("full_name ILIKE ? OR medical_record_no ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Find(&patients).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal mengambil data pasien"})
	}

	return c.JSON(fiber.Map{"data": patients})
}


func CreatePatient(c *fiber.Ctx) error {
	var patient models.Patient
	if err := c.BodyParser(&patient); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Data pasien tidak valid"})
	}

	if patient.MedicalRecordNo == "" || patient.FullName == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "No. Rekam Medis dan Nama Lengkap wajib diisi"})
	}

	if err := database.DB.Create(&patient).Error; err != nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "No. Rekam Medis sudah terdaftar atau terjadi error database"})
	}

	return c.Status(fiber.StatusCreated).JSON(patient)
}

func GetPatient(c *fiber.Ctx) error {
	id := c.Params("id")
	var patient models.Patient
	if err := database.DB.Preload("MRIScans").First(&patient, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Pasien tidak ditemukan"})
	}

	return c.JSON(patient)
}

// SCAN & AI PIPELINE HANDLERS
type  PresignedURLRequest struct {
	PatientID 	string `json:"patient_id"`
	FileName 	string `json:"file_name"` 
}

func GetPresignedURL(c *fiber.Ctx) error {
	var req PresignedURLRequest
	if err := c.BodyParser(&req); err != nil || req.FileName == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Parameter file_name diperlukan"})
	}

	objectKey := fmt.Sprintf("raw-mri/%d-%s", time.Now().Unix(), req.FileName)

	// URL endpoint upload direct storage (S3/MinIO)
	uploadURL := fmt.Sprintf("http://localhost:9000/orthovision/%s", objectKey)

	return c.JSON(fiber.Map{
		"upload_url": uploadURL,
		"file_path":  objectKey,
	})
}

type EnqueueScanRequest struct {
	PatientID string `json:"patient_id"`
	FilePath  string `json:"file_path"`
}

func EnqueueScan(c *fiber.Ctx) error {
	var req EnqueueScanRequest
	if err := c.BodyParser(&req); err != nil || req.PatientID == "" || req.FilePath == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "patient_id dan file_path wajib diisi"})
	}

	doctorID, _ := c.Locals("user_id").(string)

	scan := models.MRIScan{
		PatientID: req.PatientID,
		DoctorID:  doctorID,
		FilePath:  req.FilePath,
		Status:    models.StatusPending,
		Triage:    models.TriageGreen,
	}

	if err := database.DB.Create(&scan).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal menyimpan record MRI"})
	}

	if err := services.PushMRITask(scan.ID, scan.FilePath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal memasukkan task ke antrian AI"})
	}

	services.WSHub.Broadcast(map[string]interface{}{
		"event":   "scan_enqueued",
		"scan_id": scan.ID,
		"status":  models.StatusPending,
	})

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"message": "Pemeriksaan MRI berhasil masuk antrian analisis AI",
		"scan_id": scan.ID,
		"status":  scan.Status,
	})
}

func GetScanStatus(c *fiber.Ctx) error {
	id := c.Params("id")
	var scan models.MRIScan
	if err := database.DB.Preload("Patient").First(&scan, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Data scan MRI tidak ditemukan"})
	}

	return c.JSON(scan)
}

// AI WEBHOOK & APPROVAL DOKTER 
type AIWebhookResult struct {
	ScanID            string                 `json:"scan_id"`
	Triage            models.TriageLevel     `json:"triage"`
	ProbabilityScores map[string]interface{} `json:"probability_scores"`
	HeatmapURLs       map[string]interface{} `json:"heatmap_urls"`
	DraftReport       string                 `json:"draft_report"`
}

func ReceiveAIResults(c *fiber.Ctx) error {
	var payload AIWebhookResult
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Payload hasil AI tidak valid"})
	}

	probBytes, _ := json.Marshal(payload.ProbabilityScores)
	heatmapBytes, _ := json.Marshal(payload.HeatmapURLs)

	updates := map[string]interface{}{
		"status":             models.StatusCompleted,
		"triage":             payload.Triage,
		"probability_scores": datatypes.JSON(probBytes),
		"heatmap_urls":       datatypes.JSON(heatmapBytes),
		"draft_report":       payload.DraftReport,
		"updated_at":         time.Now(),
	}

	if err := database.DB.Model(&models.MRIScan{}).Where("id = ?", payload.ScanID).Updates(updates).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal memperbarui status scan"})
	}

	services.WSHub.Broadcast(map[string]interface{}{
		"event":   "scan_completed",
		"scan_id": payload.ScanID,
		"triage":  payload.Triage,
	})

	return c.JSON(fiber.Map{"message": "Hasil AI berhasil disimpan"})
}

func ApproveReport(c *fiber.Ctx) error {
	id := c.Params("id")
	now := time.Now()

	err := database.DB.Model(&models.MRIScan{}).Where("id = ?", id).Updates(map[string]interface{}{
		"is_approved": true,
		"approved_at": &now,
	}).Error

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal menyetujui laporan"})
	}

	return c.JSON(fiber.Map{
		"message":     "Laporan MRI berhasil divalidasi dan disetujui dokter",
		"approved_at": now,
	})
}