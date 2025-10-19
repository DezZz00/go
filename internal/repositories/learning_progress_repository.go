package repositories

import (
	"family/internal/models"
	"time"
	"gorm.io/gorm"
)

// LearningProgressRepository отвечает за работу с прогрессом обучения в БД
type LearningProgressRepository struct {
	db *gorm.DB
}

// NewLearningProgressRepository создает новый экземпляр репозитория
func NewLearningProgressRepository(db *gorm.DB) *LearningProgressRepository {
	return &LearningProgressRepository{db: db}
}

// Create создает новую запись прогресса
func (r *LearningProgressRepository) Create(progress *models.LearningProgress) error {
	return r.db.Create(progress).Error
}

// FindByID находит прогресс по ID
func (r *LearningProgressRepository) FindByID(id uint) (*models.LearningProgress, error) {
	var progress models.LearningProgress
	err := r.db.Preload("User").Preload("LearningMode").Preload("Material").First(&progress, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &progress, err
}

// FindByUserAndMode находит прогресс пользователя по конкретному режиму обучения
func (r *LearningProgressRepository) FindByUserAndMode(userID, learningModeID uint) (*models.LearningProgress, error) {
	var progress models.LearningProgress
	err := r.db.Where("user_id = ? AND learning_mode_id = ? AND material_id IS NULL", userID, learningModeID).
		First(&progress).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &progress, err
}

// FindByUserAndMaterial находит прогресс пользователя по конкретному материалу
func (r *LearningProgressRepository) FindByUserAndMaterial(userID, materialID uint) (*models.LearningProgress, error) {
	var progress models.LearningProgress
	err := r.db.Where("user_id = ? AND material_id = ?", userID, materialID).
		First(&progress).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &progress, err
}

// FindByUser находит весь прогресс пользователя
func (r *LearningProgressRepository) FindByUser(userID uint, limit, offset int) ([]models.LearningProgress, error) {
	var progress []models.LearningProgress
	err := r.db.Preload("LearningMode").Preload("Material").
		Where("user_id = ?", userID).
		Order("updated_at DESC").
		Limit(limit).Offset(offset).
		Find(&progress).Error
	return progress, err
}

// FindByLearningMode находит прогресс всех пользователей по режиму обучения
func (r *LearningProgressRepository) FindByLearningMode(learningModeID uint, limit, offset int) ([]models.LearningProgress, error) {
	var progress []models.LearningProgress
	err := r.db.Preload("User").Preload("Material").
		Where("learning_mode_id = ?", learningModeID).
		Order("updated_at DESC").
		Limit(limit).Offset(offset).
		Find(&progress).Error
	return progress, err
}

// FindUserProgressInMode находит прогресс пользователя по всем материалам в режиме обучения
func (r *LearningProgressRepository) FindUserProgressInMode(userID, learningModeID uint) ([]models.LearningProgress, error) {
	var progress []models.LearningProgress
	err := r.db.Preload("Material").
		Where("user_id = ? AND learning_mode_id = ?", userID, learningModeID).
		Order("created_at ASC").
		Find(&progress).Error
	return progress, err
}

// FindCompletedMaterials находит завершенные материалы пользователя в режиме обучения
func (r *LearningProgressRepository) FindCompletedMaterials(userID, learningModeID uint) ([]models.LearningProgress, error) {
	var progress []models.LearningProgress
	err := r.db.Preload("Material").
		Where("user_id = ? AND learning_mode_id = ? AND status = ? AND material_id IS NOT NULL", 
			userID, learningModeID, "completed").
		Order("completed_at DESC").
		Find(&progress).Error
	return progress, err
}

// Update обновляет прогресс
func (r *LearningProgressRepository) Update(progress *models.LearningProgress) error {
	return r.db.Save(progress).Error
}

// UpdateStatus обновляет только статус прогресса
func (r *LearningProgressRepository) UpdateStatus(id uint, status string) error {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}
	
	if status == "completed" {
		now := time.Now()
		updates["completed_at"] = &now
	}
	
	return r.db.Model(&models.LearningProgress{}).Where("id = ?", id).Updates(updates).Error
}

// UpdateScore обновляет баллы и статус
func (r *LearningProgressRepository) UpdateScore(id uint, score, maxScore int, status string) error {
	updates := map[string]interface{}{
		"score":      score,
		"max_score":  maxScore,
		"status":     status,
		"updated_at": time.Now(),
	}
	
	if status == "completed" {
		now := time.Now()
		updates["completed_at"] = &now
	}
	
	return r.db.Model(&models.LearningProgress{}).Where("id = ?", id).Updates(updates).Error
}

// IncrementAttempts увеличивает счетчик попыток
func (r *LearningProgressRepository) IncrementAttempts(id uint) error {
	now := time.Now()
	return r.db.Model(&models.LearningProgress{}).Where("id = ?", id).Updates(map[string]interface{}{
		"attempts_count":  gorm.Expr("attempts_count + 1"),
		"last_attempt_at": &now,
		"updated_at":      now,
	}).Error
}

// AddTimeSpent добавляет время к общему времени изучения
func (r *LearningProgressRepository) AddTimeSpent(id uint, additionalMinutes int) error {
	return r.db.Model(&models.LearningProgress{}).Where("id = ?", id).Updates(map[string]interface{}{
		"time_spent": gorm.Expr("time_spent + ?", additionalMinutes),
		"updated_at": time.Now(),
	}).Error
}

// Delete удаляет запись прогресса
func (r *LearningProgressRepository) Delete(id uint) error {
	return r.db.Delete(&models.LearningProgress{}, id).Error
}

// GetUserStats получает статистику пользователя
func (r *LearningProgressRepository) GetUserStats(userID uint) (map[string]interface{}, error) {
	var stats struct {
		TotalMaterials    int64
		CompletedMaterials int64
		TotalScore        int64
		TotalTimeSpent    int64
		ActiveModes       int64
	}

	// Общее количество материалов, с которыми взаимодействовал пользователь
	r.db.Model(&models.LearningProgress{}).
		Where("user_id = ? AND material_id IS NOT NULL", userID).
		Count(&stats.TotalMaterials)

	// Завершенные материалы
	r.db.Model(&models.LearningProgress{}).
		Where("user_id = ? AND material_id IS NOT NULL AND status = ?", userID, "completed").
		Count(&stats.CompletedMaterials)

	// Общий счет
	r.db.Model(&models.LearningProgress{}).
		Where("user_id = ?", userID).
		Select("COALESCE(SUM(score), 0)").
		Scan(&stats.TotalScore)

	// Общее время
	r.db.Model(&models.LearningProgress{}).
		Where("user_id = ?", userID).
		Select("COALESCE(SUM(time_spent), 0)").
		Scan(&stats.TotalTimeSpent)

	// Активные режимы (режимы, где есть прогресс)
	r.db.Model(&models.LearningProgress{}).
		Where("user_id = ?", userID).
		Distinct("learning_mode_id").
		Count(&stats.ActiveModes)

	return map[string]interface{}{
		"total_materials":     stats.TotalMaterials,
		"completed_materials": stats.CompletedMaterials,
		"total_score":         stats.TotalScore,
		"total_time_spent":    stats.TotalTimeSpent,
		"active_modes":        stats.ActiveModes,
		"completion_rate":     float64(stats.CompletedMaterials) / float64(stats.TotalMaterials) * 100,
	}, nil
}