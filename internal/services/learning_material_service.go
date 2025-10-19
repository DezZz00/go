package services

import (
	"errors"
	"family/internal/models"
	"family/internal/repositories"
)

// LearningMaterialService содержит бизнес-логику работы с учебными материалами
type LearningMaterialService struct {
	materialRepo     *repositories.LearningMaterialRepository
	learningModeRepo *repositories.LearningModeRepository
	progressRepo     *repositories.LearningProgressRepository
}

// NewLearningMaterialService создает новый экземпляр сервиса
func NewLearningMaterialService(
	materialRepo *repositories.LearningMaterialRepository,
	learningModeRepo *repositories.LearningModeRepository,
	progressRepo *repositories.LearningProgressRepository,
) *LearningMaterialService {
	return &LearningMaterialService{
		materialRepo:     materialRepo,
		learningModeRepo: learningModeRepo,
		progressRepo:     progressRepo,
	}
}

// CreateLearningMaterial создает новый учебный материал с валидацией
func (s *LearningMaterialService) CreateLearningMaterial(
	learningModeID uint,
	title, description, content, materialType string,
	difficulty, estimatedTime, points, orderIndex int,
	mediaURL string,
) (*models.LearningMaterial, error) {
	// Валидация
	if title == "" {
		return nil, errors.New("название материала обязательно")
	}
	if learningModeID == 0 {
		return nil, errors.New("ID режима обучения обязателен")
	}

	// Проверяем, существует ли режим обучения
	mode, err := s.learningModeRepo.FindByID(learningModeID)
	if err != nil {
		return nil, err
	}
	if mode == nil {
		return nil, errors.New("режим обучения не найден")
	}

	// Валидация типа материала
	validTypes := map[string]bool{
		"text":     true,
		"video":    true,
		"quiz":     true,
		"game":     true,
		"exercise": true,
	}
	if materialType == "" {
		materialType = "text"
	}
	if !validTypes[materialType] {
		return nil, errors.New("неверный тип материала")
	}

	// Валидация уровня сложности
	if difficulty < 1 || difficulty > 5 {
		difficulty = 1
	}

	// Создаем материал
	material := &models.LearningMaterial{
		LearningModeID: learningModeID,
		Title:          title,
		Description:    description,
		Content:        content,
		MaterialType:   materialType,
		Difficulty:     difficulty,
		EstimatedTime:  estimatedTime,
		Points:         points,
		OrderIndex:     orderIndex,
		MediaURL:       mediaURL,
		IsActive:       true,
	}

	if err := s.materialRepo.Create(material); err != nil {
		return nil, err
	}

	return material, nil
}

// GetLearningMaterialByID возвращает учебный материал по ID
func (s *LearningMaterialService) GetLearningMaterialByID(id uint) (*models.LearningMaterial, error) {
	if id == 0 {
		return nil, errors.New("неверный ID материала")
	}
	return s.materialRepo.FindByID(id)
}

// GetMaterialsByLearningMode возвращает материалы для конкретного режима обучения
func (s *LearningMaterialService) GetMaterialsByLearningMode(learningModeID uint, includeInactive bool) ([]models.LearningMaterial, error) {
	if learningModeID == 0 {
		return nil, errors.New("неверный ID режима обучения")
	}

	var isActive *bool
	if !includeInactive {
		active := true
		isActive = &active
	}

	return s.materialRepo.FindByLearningModeID(learningModeID, isActive)
}

// GetAllLearningMaterials возвращает список материалов с фильтрацией
func (s *LearningMaterialService) GetAllLearningMaterials(
	learningModeID *uint,
	materialType string,
	difficulty *int,
	includeInactive bool,
	page, limit int,
) ([]models.LearningMaterial, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	var isActive *bool
	if !includeInactive {
		active := true
		isActive = &active
	}

	return s.materialRepo.FindAll(learningModeID, materialType, difficulty, isActive, limit, offset)
}

// UpdateLearningMaterial обновляет данные учебного материала
func (s *LearningMaterialService) UpdateLearningMaterial(
	id uint,
	title, description, content, materialType string,
	difficulty, estimatedTime, points, orderIndex int,
	mediaURL string,
) (*models.LearningMaterial, error) {
	// Находим материал
	material, err := s.materialRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if material == nil {
		return nil, errors.New("материал не найден")
	}

	// Обновляем поля
	if title != "" {
		material.Title = title
	}
	if description != "" {
		material.Description = description
	}
	if content != "" {
		material.Content = content
	}
	if materialType != "" {
		validTypes := map[string]bool{
			"text":     true,
			"video":    true,
			"quiz":     true,
			"game":     true,
			"exercise": true,
		}
		if !validTypes[materialType] {
			return nil, errors.New("неверный тип материала")
		}
		material.MaterialType = materialType
	}
	if difficulty > 0 {
		if difficulty < 1 || difficulty > 5 {
			return nil, errors.New("уровень сложности должен быть от 1 до 5")
		}
		material.Difficulty = difficulty
	}
	if estimatedTime >= 0 {
		material.EstimatedTime = estimatedTime
	}
	if points >= 0 {
		material.Points = points
	}
	if orderIndex >= 0 {
		material.OrderIndex = orderIndex
	}
	if mediaURL != "" {
		material.MediaURL = mediaURL
	}

	// Сохраняем изменения
	if err := s.materialRepo.Update(material); err != nil {
		return nil, err
	}

	return material, nil
}

// ReorderMaterials изменяет порядок материалов в режиме обучения
func (s *LearningMaterialService) ReorderMaterials(learningModeID uint, materialIDs []uint) error {
	if learningModeID == 0 {
		return errors.New("неверный ID режима обучения")
	}

	// Проверяем, что все материалы принадлежат указанному режиму обучения
	for i, materialID := range materialIDs {
		material, err := s.materialRepo.FindByID(materialID)
		if err != nil {
			return err
		}
		if material == nil {
			return errors.New("материал не найден")
		}
		if material.LearningModeID != learningModeID {
			return errors.New("материал не принадлежит указанному режиму обучения")
		}

		// Обновляем порядковый индекс
		if err := s.materialRepo.UpdateOrderIndex(materialID, i); err != nil {
			return err
		}
	}

	return nil
}

// GetNextMaterial возвращает следующий материал в последовательности
func (s *LearningMaterialService) GetNextMaterial(materialID uint) (*models.LearningMaterial, error) {
	// Получаем текущий материал
	currentMaterial, err := s.materialRepo.FindByID(materialID)
	if err != nil {
		return nil, err
	}
	if currentMaterial == nil {
		return nil, errors.New("материал не найден")
	}

	return s.materialRepo.GetNextMaterial(currentMaterial.LearningModeID, currentMaterial.OrderIndex)
}

// GetPreviousMaterial возвращает предыдущий материал в последовательности
func (s *LearningMaterialService) GetPreviousMaterial(materialID uint) (*models.LearningMaterial, error) {
	// Получаем текущий материал
	currentMaterial, err := s.materialRepo.FindByID(materialID)
	if err != nil {
		return nil, err
	}
	if currentMaterial == nil {
		return nil, errors.New("материал не найден")
	}

	return s.materialRepo.GetPreviousMaterial(currentMaterial.LearningModeID, currentMaterial.OrderIndex)
}

// ActivateLearningMaterial активирует материал
func (s *LearningMaterialService) ActivateLearningMaterial(id uint) error {
	material, err := s.materialRepo.FindByID(id)
	if err != nil {
		return err
	}
	if material == nil {
		return errors.New("материал не найден")
	}

	material.IsActive = true
	return s.materialRepo.Update(material)
}

// DeactivateLearningMaterial деактивирует материал
func (s *LearningMaterialService) DeactivateLearningMaterial(id uint) error {
	material, err := s.materialRepo.FindByID(id)
	if err != nil {
		return err
	}
	if material == nil {
		return errors.New("материал не найден")
	}

	material.IsActive = false
	return s.materialRepo.Update(material)
}

// DeleteLearningMaterial удаляет материал (мягкое удаление)
func (s *LearningMaterialService) DeleteLearningMaterial(id uint) error {
	if id == 0 {
		return errors.New("неверный ID материала")
	}
	return s.materialRepo.Delete(id)
}

// GetMaterialWithProgress возвращает материал с прогрессом пользователя
func (s *LearningMaterialService) GetMaterialWithProgress(materialID, userID uint) (map[string]interface{}, error) {
	// Получаем материал
	material, err := s.materialRepo.FindByID(materialID)
	if err != nil {
		return nil, err
	}
	if material == nil {
		return nil, errors.New("материал не найден")
	}

	// Получаем прогресс пользователя
	progress, err := s.progressRepo.FindByUserAndMaterial(userID, materialID)
	if err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"material": material,
	}

	if progress != nil {
		result["progress"] = map[string]interface{}{
			"status":              progress.Status,
			"score":               progress.Score,
			"max_score":           progress.MaxScore,
			"progress_percentage": progress.GetProgressPercentage(),
			"time_spent":          progress.TimeSpent,
			"attempts_count":      progress.AttemptsCount,
			"completed":           progress.IsCompleted(),
			"last_attempt_at":     progress.LastAttemptAt,
			"completed_at":        progress.CompletedAt,
		}
	} else {
		result["progress"] = map[string]interface{}{
			"status":              "not_started",
			"score":               0,
			"max_score":           0,
			"progress_percentage": 0.0,
			"time_spent":          0,
			"attempts_count":      0,
			"completed":           false,
			"last_attempt_at":     nil,
			"completed_at":        nil,
		}
	}

	return result, nil
}