package models

import (
	"time"
)

// LearningProgress представляет прогресс пользователя в обучении
type LearningProgress struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	UserID          uint      `gorm:"not null;index" json:"user_id"`                // Связь с пользователем
	LearningModeID  uint      `gorm:"not null;index" json:"learning_mode_id"`       // Связь с режимом обучения
	MaterialID      *uint     `gorm:"index" json:"material_id"`                     // Связь с конкретным материалом (может быть NULL для общего прогресса)
	Status          string    `gorm:"size:20;not null;default:'not_started'" json:"status"` // Статус (not_started, in_progress, completed, failed)
	Score           int       `gorm:"default:0" json:"score"`                       // Набранные баллы
	MaxScore        int       `gorm:"default:0" json:"max_score"`                   // Максимально возможные баллы
	TimeSpent       int       `gorm:"default:0" json:"time_spent"`                  // Время, потраченное на изучение (в минутах)
	AttemptsCount   int       `gorm:"default:0" json:"attempts_count"`              // Количество попыток
	LastAttemptAt   *time.Time `json:"last_attempt_at"`                             // Время последней попытки
	CompletedAt     *time.Time `json:"completed_at"`                                // Время завершения
	Notes           string    `gorm:"type:text" json:"notes"`                       // Заметки или дополнительная информация
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	// Связи
	User         User             `gorm:"foreignKey:UserID" json:"user,omitempty"`
	LearningMode LearningMode     `gorm:"foreignKey:LearningModeID" json:"learning_mode,omitempty"`
	Material     *LearningMaterial `gorm:"foreignKey:MaterialID" json:"material,omitempty"`
}

// TableName указывает имя таблицы в БД
func (LearningProgress) TableName() string {
	return "learning_progress"
}

// GetProgressPercentage вычисляет процент выполнения
func (lp *LearningProgress) GetProgressPercentage() float64 {
	if lp.MaxScore == 0 {
		return 0
	}
	return float64(lp.Score) / float64(lp.MaxScore) * 100
}

// IsCompleted проверяет, завершен ли материал
func (lp *LearningProgress) IsCompleted() bool {
	return lp.Status == "completed"
}