package migrations

import (
	"log"

	"employee-management-api/config"
	"employee-management-api/models"
)

func Migrate() {
	err := config.DB.AutoMigrate(
		&models.User{},
	)

	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	log.Println("Database migrated successfully")
}