package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Role string

const (
	RoleDoctor Role = "dokter"
	RoleAdmin  Role = "admin"
)

type User struct {
	ID           string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Email        string         `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string         `gorm:"not null" json:"-"`
	FullName     string         `gorm:"not null" json:"full_name"`
	EmployeeID   string         `gorm:"uniqueIndex;not null" json:"employee_id"` // NIP / NIK / ID Pegawai
	Role         Role           `gorm:"type:varchar(20);default:'dokter'" json:"role"`
	AvatarURL    string         `json:"avatar_url"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type Gender string

const (
	GenderMale   Gender = "L"
	GenderFemale Gender = "P"
)

type Patient struct {
	ID             string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	MedicalRecordNo string        `gorm:"uniqueIndex;not null" json:"medical_record_no"` // No. RM
	FullName       string         `gorm:"not null" json:"full_name"`
	Gender         Gender         `gorm:"type:varchar(2);not null" json:"gender"`
	BirthDate      time.Time      `json:"birth_date"`
	MedicalHistory string         `gorm:"type:text" json:"medical_history"`
	CurrentDiagnosis string       `gorm:"type:text" json:"current_diagnosis"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	MRIScans []MRIScan `gorm:"foreignKey:PatientID" json:"mri_scans,omitempty"`
}

type TriageLevel string

const (
	TriageRed    TriageLevel = "Merah"  // Gawat Darurat
	TriageYellow TriageLevel = "Kuning" // Gawat Tidak Darurat
	TriageGreen  TriageLevel = "Hijau"  // Normal / Ringan
)

type AnalysisStatus string

const (
	StatusPending    AnalysisStatus = "Menunggu"
	StatusProcessing AnalysisStatus = "Diproses"
	StatusCompleted  AnalysisStatus = "Selesai"
	StatusFailed     AnalysisStatus = "Gagal"
)

type MRIScan struct {
	ID              string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	PatientID       string         `gorm:"type:uuid;not null;index" json:"patient_id"`
	DoctorID        string         `gorm:"type:uuid;index" json:"doctor_id"`
	FilePath        string         `gorm:"not null" json:"file_path"` // S3 / Storage key
	Status          AnalysisStatus `gorm:"type:varchar(20);default:'Menunggu';index" json:"status"`
	Triage          TriageLevel    `gorm:"type:varchar(20);index" json:"triage"`
	ProbabilityScores datatypes.JSON `json:"probability_scores"` // 12 kelainan (ACL, Meniscus, etc.)
	HeatmapURLs     datatypes.JSON `json:"heatmap_urls"`        // Grad-CAM outputs & smart slices
	DraftReport     string         `gorm:"type:text" json:"draft_report"`
	IsApproved      bool           `gorm:"default:false" json:"is_approved"`
	ApprovedAt      *time.Time     `json:"approved_at"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`

	Patient Patient `gorm:"constraint:OnDelete:CASCADE;" json:"patient,omitempty"`
}
