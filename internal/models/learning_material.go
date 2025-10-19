package models

import (
	"time"
)

// LearningMaterial представляет учебный материал в системе
type LearningMaterial struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	LearningModeID  uint      `gorm:"not null;index" json:"learning_mode_id"`       // Связь с режимом обучения
	Title           string    `gorm:"size:200;not null" json:"title"`               // Название материала
	Description     string    `gorm:"type:text" json:"description"`                 // Описание материала
	Content         string    `gorm:"type:text" json:"content"`                     // Содержимое (может быть JSON для интерактивных заданий)
	MaterialType    string    `gorm:"size:50;not null" json:"material_type"`        // Тип материала (text, video, quiz, game, exercise)
	Difficulty      int       `gorm:"not null;default:1" json:"difficulty"`         // Уровень сложности (1-5)
	EstimatedTime   int       `gorm:"default:0" json:"estimated_time"`              // Примерное время выполнения в минутах
	Points          int       `gorm:"default:0" json:"points"`                      // Количество баллов за выполнение
	OrderIndex      int       `gorm:"not null;default:0" json:"order_index"`        // Порядок в списке материалов
	IsActive        bool      `gorm:"default:true" json:"is_active"`                // Активен ли материал
	Prerequisites   string    `gorm:"type:text" json:"prerequisites"`               // JSON с ID материалов-предпосылок
	MediaURL        string    `gorm:"size:500" json:"media_url"`                    // URL медиа-файла (если есть)
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	// Связи
	LearningMode LearningMode       `gorm:"foreignKey:LearningModeID" json:"learning_mode,omitempty"`
	Progress     []LearningProgress `gorm:"foreignKey:MaterialID" json:"progress,omitempty"`
}

// TableName указывает имя таблицы в БД
func (LearningMaterial) TableName() string {
	return "learning_materials"
}