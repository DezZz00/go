package models

import (
	"time"
)

// LearningMode представляет режим обучения в системе
type LearningMode struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:100;not null" json:"name"`                    // Название режима (например, "Математика", "Русский язык")
	Description string    `gorm:"type:text" json:"description"`                     // Описание режима
	Category    string    `gorm:"size:50;not null" json:"category"`                 // Категория (школьные предметы, развивающие игры, etc.)
	AgeGroup    string    `gorm:"size:20;not null" json:"age_group"`                // Возрастная группа (3-5, 6-8, 9-12, etc.)
	Difficulty  string    `gorm:"size:20;not null;default:'beginner'" json:"difficulty"` // Уровень сложности (beginner, intermediate, advanced)
	IsActive    bool      `gorm:"default:true" json:"is_active"`                    // Активен ли режим
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Связи
	Materials []LearningMaterial `gorm:"foreignKey:LearningModeID" json:"materials,omitempty"`
	Progress  []LearningProgress `gorm:"foreignKey:LearningModeID" json:"progress,omitempty"`
}

// TableName указывает имя таблицы в БД
func (LearningMode) TableName() string {
	return "learning_modes"
}