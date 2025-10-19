package repositories

import (
	"family/internal/models"
	"gorm.io/gorm"
)

// LearningMaterialRepository отвечает за работу с учебными материалами в БД
type LearningMaterialRepository struct {
	db *gorm.DB
}

// NewLearningMaterialRepository создает новый экземпляр репозитория
func NewLearningMaterialRepository(db *gorm.DB) *LearningMaterialRepository {
	return &LearningMaterialRepository{db: db}
}

// Create создает новый учебный материал
func (r *LearningMaterialRepository) Create(material *models.LearningMaterial) error {
	return r.db.Create(material).Error
}

// FindByID находит учебный материал по ID
func (r *LearningMaterialRepository) FindByID(id uint) (*models.LearningMaterial, error) {
	var material models.LearningMaterial
	err := r.db.Preload("LearningMode").Preload("Progress").First(&material, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &material, err
}

// FindByLearningModeID находит все материалы для конкретного режима обучения
func (r *LearningMaterialRepository) FindByLearningModeID(learningModeID uint, isActive *bool) ([]models.LearningMaterial, error) {
	var materials []models.LearningMaterial
	query := r.db.Where("learning_mode_id = ?", learningModeID)
	
	if isActive != nil {
		query = query.Where("is_active = ?", *isActive)
	}
	
	err := query.Order("order_index ASC").Find(&materials).Error
	return materials, err
}

// FindByType находит материалы по типу
func (r *LearningMaterialRepository) FindByType(materialType string, limit, offset int) ([]models.LearningMaterial, error) {
	var materials []models.LearningMaterial
	err := r.db.Where("material_type = ? AND is_active = ?", materialType, true).
		Limit(limit).Offset(offset).
		Order("order_index ASC").
		Find(&materials).Error
	return materials, err
}

// FindByDifficulty находит материалы по уровню сложности
func (r *LearningMaterialRepository) FindByDifficulty(difficulty int, learningModeID *uint) ([]models.LearningMaterial, error) {
	var materials []models.LearningMaterial
	query := r.db.Where("difficulty = ? AND is_active = ?", difficulty, true)
	
	if learningModeID != nil {
		query = query.Where("learning_mode_id = ?", *learningModeID)
	}
	
	err := query.Order("order_index ASC").Find(&materials).Error
	return materials, err
}

// FindAll возвращает все учебные материалы с фильтрацией
func (r *LearningMaterialRepository) FindAll(learningModeID *uint, materialType string, difficulty *int, isActive *bool, limit, offset int) ([]models.LearningMaterial, error) {
	var materials []models.LearningMaterial
	query := r.db.Model(&models.LearningMaterial{})

	if learningModeID != nil {
		query = query.Where("learning_mode_id = ?", *learningModeID)
	}
	if materialType != "" {
		query = query.Where("material_type = ?", materialType)
	}
	if difficulty != nil {
		query = query.Where("difficulty = ?", *difficulty)
	}
	if isActive != nil {
		query = query.Where("is_active = ?", *isActive)
	}

	err := query.Order("learning_mode_id ASC, order_index ASC").
		Limit(limit).Offset(offset).
		Find(&materials).Error
	return materials, err
}

// Update обновляет данные учебного материала
func (r *LearningMaterialRepository) Update(material *models.LearningMaterial) error {
	return r.db.Save(material).Error
}

// UpdateOrderIndex обновляет порядок материалов в режиме обучения
func (r *LearningMaterialRepository) UpdateOrderIndex(materialID uint, newOrderIndex int) error {
	return r.db.Model(&models.LearningMaterial{}).
		Where("id = ?", materialID).
		Update("order_index", newOrderIndex).Error
}

// Delete удаляет учебный материал по ID (мягкое удаление - деактивация)
func (r *LearningMaterialRepository) Delete(id uint) error {
	return r.db.Model(&models.LearningMaterial{}).Where("id = ?", id).Update("is_active", false).Error
}

// HardDelete полностью удаляет учебный материал из БД
func (r *LearningMaterialRepository) HardDelete(id uint) error {
	return r.db.Delete(&models.LearningMaterial{}, id).Error
}

// GetNextMaterial находит следующий материал в последовательности
func (r *LearningMaterialRepository) GetNextMaterial(learningModeID uint, currentOrderIndex int) (*models.LearningMaterial, error) {
	var material models.LearningMaterial
	err := r.db.Where("learning_mode_id = ? AND order_index > ? AND is_active = ?", 
		learningModeID, currentOrderIndex, true).
		Order("order_index ASC").
		First(&material).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &material, err
}

// GetPreviousMaterial находит предыдущий материал в последовательности
func (r *LearningMaterialRepository) GetPreviousMaterial(learningModeID uint, currentOrderIndex int) (*models.LearningMaterial, error) {
	var material models.LearningMaterial
	err := r.db.Where("learning_mode_id = ? AND order_index < ? AND is_active = ?", 
		learningModeID, currentOrderIndex, true).
		Order("order_index DESC").
		First(&material).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &material, err
}