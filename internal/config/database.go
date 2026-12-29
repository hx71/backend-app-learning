package config

import (
	"log"

	"app-learning-backend/internal/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func ConnectDatabase(dsn string) *gorm.DB {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("gagal terhubung ke MySQL: %v", err)
	}

	if !db.Migrator().HasTable(&models.User{}) || !db.Migrator().HasTable(&models.Post{}) {
		if err := db.AutoMigrate(&models.User{}, &models.Post{}); err != nil {
			log.Fatalf("gagal menjalankan auto-migrate: %v", err)
		}
	}

	return db
}
