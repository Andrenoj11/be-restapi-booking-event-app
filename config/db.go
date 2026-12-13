package config

import (
	"be-restapi-booking-event-app/models"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := os.Getenv("DATABASE_URI")
	if dsn == "" {
		log.Fatal("Environment variabel belum diisi")
	}

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Gagal connect ke db", err)
	}

	err = database.AutoMigrate(&models.Event{})
	if err != nil {
		log.Fatal("Gagal melakukan migration db :", err)
	}

	DB = database
	log.Println("Berhasil connect ke db")
}
