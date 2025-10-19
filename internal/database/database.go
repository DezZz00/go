package database

import (
	"log"
	"family/internal/config"
	"family/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB глобальная переменная для подключения к БД (в продакшне лучше использовать dependency injection)
var DB *gorm.DB

// Connect устанавливает подключение к базе данных
func Connect(cfg *config.Config) error {
	var err error
	DB, err = gorm.Open(postgres.Open(cfg.DatabaseUrl), &gorm.Config{})
	if err != nil {
		return err
	}

	log.Println("Connected to database successfully")
	return nil
}

// RunMigrations запускает автоматические миграции
func RunMigrations() error {
	err := DB.AutoMigrate(
		&models.User{},
		&models.LearningMode{},
		&models.LearningMaterial{},
		&models.LearningProgress{},
	)
	if err != nil {
		return err
	}

	log.Println("Database migrations completed successfully")
	return nil
}

// GetDB возвращает подключение к БД
func GetDB() *gorm.DB {
	return DB
}