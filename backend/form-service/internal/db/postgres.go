package db

import (
	"log"

	"github.com/saf2k/it-exit-form/backend/form-service/internal/config"
	"github.com/saf2k/it-exit-form/backend/form-service/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgres(cfg *config.Config) *gorm.DB {
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to Postgres: %v", err)
	}

	// Enable uuid extension
	db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`)

	// Auto-migrate all models
	if err := db.AutoMigrate(
		&models.Template{},
		&models.TemplateField{},
		&models.Submission{}, // Add this line
	); err != nil {
		log.Fatalf("AutoMigrate failed: %v", err)
	}

	return db
}
