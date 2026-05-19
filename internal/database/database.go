package database

import (
	"log"

	"github.com/geekreflex/notes-api/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Connect(dbPath string) {
	var err error

	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := DB.AutoMigrate(&models.User{}, &models.Note{}); err != nil {
		log.Fatal("Failed to run database migrations:", err)
	}

	log.Println("Database connected and migrated successfully")
}
