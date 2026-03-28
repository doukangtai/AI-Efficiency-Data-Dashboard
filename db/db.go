package db

import (
	"fmt"
	"log"
	"os"

	"AI-Efficiency-Data-Dashboard/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"golang.org/x/crypto/bcrypt"
)

func InitDB() *gorm.DB {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// Default local development DSN if env is not set
		dsn = "host=localhost user=postgres password=secret dbname=ai_dashboard port=5432 sslmode=disable"
	}

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Printf("Warning: Failed to connect to PostgreSQL: %v. Dashboard will use mock data.", err)
		// Return an empty DB object or handle nil in handlers
		// For now, let's allow it to be nil and handle it in main.go
		return nil
	}

	// Auto-migrate models
	err = database.AutoMigrate(
		&models.AdminUser{},
		&models.TokenUsage{},
		&models.PRSiliconMetric{},
		&models.DeploymentMetric{},
		&models.TeamUsageStats{},
		&models.ProjectEfficiency{},
		&models.Calibration{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Create a default admin if none exists
	var count int64
	database.Model(&models.AdminUser{}).Count(&count)
	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		database.Create(&models.AdminUser{
			Username: "admin",
			Password: string(hashedPassword),
		})
		fmt.Println("Default admin user created: admin / admin123")
	}

	return database
}
