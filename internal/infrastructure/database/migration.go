package database

import (
	"log"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/entities"
	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) {
	err := db.AutoMigrate(
		&entities.Place{},
		&entities.PlacePhoto{},
	)
	if err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Println("Migrations executed successfully")
}
