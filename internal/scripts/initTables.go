package scripts

import (
	"interviewLiveCode/internal/infra/models"
	"log"

	"gorm.io/gorm"
)

// InitTables auto-migrates the User and Address tables
func InitTables(db *gorm.DB) error {
	log.Println("Initializing database tables...")

	err := db.AutoMigrate(
		&models.User{},
		&models.Address{},
	)
	if err != nil {
		log.Printf("Failed to initialize tables: %v\n", err)
		return err
	}

	log.Println("Tables initialized successfully")
	return nil
}
