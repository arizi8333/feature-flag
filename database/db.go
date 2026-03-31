package database

import (
	"fmt"
	"log"

	"github.com/alfarizi/feature-flag/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	dsn := "host=localhost user=postgres password=password dbname=feature_flags port=5433 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	fmt.Println("Database connection established")

	// Automigrate
	err = db.AutoMigrate(&models.Flag{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	DB = db
}
