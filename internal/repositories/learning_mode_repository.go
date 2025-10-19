package repositories

import (
	"family/internal/models"
	"gorm.io/gorm"
)

// LearningModeRepository отвечает за работу с режимами обучения в БД
type LearningModeRepository struct {
	db *gorm.DB
}

// NewLearningModeRepository создает новый экземпляр репозитория
func NewLearningModeRepository(db *gorm.DB) *LearningModeRepository {
	return &LearningModeRepository{db: db}
}

// Create создает новый режим обучения
func (r *LearningModeRepository) Create(mode *models.LearningMode) error {
	return r.db.Create(mode).Error
}

// FindByID находит режим обучения по ID
func (r *LearningModeRepository) FindByID(id uint) (*models.LearningMode, error) {
	var mode models.LearningMode
	err := r.db.Preload("Materials").Preload("Progress").First(&mode, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &mode, err
}

// FindAll возвращает все режимы обучения с фильтрацией
func (r *LearningModeRepository) FindAll(category, ageGroup string, isActive *bool, limit, offset int) ([]models.LearningMode, error) {
	var modes []models.LearningMode
	query := r.db.Model(&models.LearningMode{})

	if category != "" {
		query = query.Where("category = ?", category)
	}
	if ageGroup != "" {
		query = query.Where("age_group = ?", ageGroup)
	}
	if isActive != nil {
		query = query.Where("is_active = ?", *isActive)
	}

	err := query.Limit(limit).Offset(offset).Find(&modes).Error
	return modes, err
}

// FindByCategory находит режимы обучения по категории
func (r *LearningModeRepository) FindByCategory(category string) ([]models.LearningMode, error) {
	var modes []models.LearningMode
	err := r.db.Where("category = ? AND is_active = ?", category, true).Find(&modes).Error
	return modes, err
}

// FindByAgeGroup находит режимы обучения по возрастной группе
func (r *LearningModeRepository) FindByAgeGroup(ageGroup string) ([]models.LearningMode, error) {
	var modes []models.LearningMode
	err := r.db.Where("age_group = ? AND is_active = ?", ageGroup, true).Find(&modes).Error
	return modes, err
}

// Update обновляет данные режима обучения
func (r *LearningModeRepository) Update(mode *models.LearningMode) error {
	return r.db.Save(mode).Error
}

// Delete удаляет режим обучения по ID (мягкое удаление - деактивация)
func (r *LearningModeRepository) Delete(id uint) error {
	return r.db.Model(&models.LearningMode{}).Where("id = ?", id).Update("is_active", false).Error
}

// HardDelete полностью удаляет режим обучения из БД
func (r *LearningModeRepository) HardDelete(id uint) error {
	return r.db.Delete(&models.LearningMode{}, id).Error
}