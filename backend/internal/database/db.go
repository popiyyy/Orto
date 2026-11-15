package database

import (
	"log"

	"orthovision-backend/internal/config"
	"orthovision-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDB(cfg *config.Config) *gorm.DB {
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Printf("[database] Warning: Failed to connect to PostgreSQL: %v (Auto-retry or dev mode)", err)
		return nil
	}

	// ponytail: automatic migration cuts migration tool boilerplate for rapid prototyping
	err = db.AutoMigrate(
		&models.User{},
		&models.Patient{},
		&models.MRIScan{},
	)
	if err != nil {
		log.Fatalf("[database] AutoMigrate error: %v", err)
	}

	DB = db
	log.Println("[database] Connected and migrated successfully.")
	return db
}
