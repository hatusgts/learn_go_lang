package db

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	// Import your models so we can auto-migrate them
	"go_project/internal/models"
)

func InitDB() (*gorm.DB, error) {
	// 1. Connection String (DSN)
	dsn := "host=localhost user=postgres password=123456 dbname=go_lang port=5432 sslmode=disable"

	// 2. Open Connection
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// 3. AutoMigrate
	// This creates the 'users', 'items', and 'operations' tables automatically
	err = database.AutoMigrate(&models.User{}, &models.Item{}, &models.Operation{})
	if err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return database, nil
}
