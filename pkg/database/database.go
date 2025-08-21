package database

import (
	"fmt"
	"log"

	"go-training/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect(dsn string) {
	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	fmt.Println("Database connected")
}

func Migrate() {
	DB.AutoMigrate(&models.User{}, &models.Team{}, &models.Folder{}, &models.Note{})
	fmt.Println("Database migrated")
}
