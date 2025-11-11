package database

import (
	"fmt"
	"go-backend/config"
	"go-backend/models"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	cfg := config.LoadConfig()
	dsn := cfg.GetDSN()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}

	// Auto migrate models
	db.AutoMigrate(&models.User{})

	DB = db
	fmt.Println("✅ Database connected successfully!")
}
