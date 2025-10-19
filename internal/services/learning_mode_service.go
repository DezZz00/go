package services

import (
	"errors"
	"family/internal/models"
	"family/internal/repositories"
)

// LearningModeService содержит бизнес-логику работы с режимами обучения
type LearningModeService struct {
	learningModeRepo *repositories.LearningModeRepository
	materialRepo     *repositories.LearningMaterialRepository
	progressRepo     *repositories.LearningProgressRepository
}

// NewLearningModeService создает новый экземпляр сервиса
func NewLearningModeService(
	learningModeRepo *repositories.LearningModeRepository,
	materialRepo *repositories.LearningMaterialRepository,
	progressRepo *repositories.LearningProgressRepository,
) *LearningModeService {
	return &LearningModeService{
		learningModeRepo: learningModeRepo,
		materialRepo:     materialRepo,
		progressRepo:     progressRepo,
	}
}

// CreateLearningMode создает новый режим обучения с валидацией
func (s *LearningModeService) CreateLearningMode(name, description, category, ageGroup, difficulty string) (*models.LearningMode, error) {
	// Валидация
	if name == "" {
		return nil, errors.New("название режима обучения обязательно")
	}
	if category == "" {
		return nil, errors.New("категория обязательна")
	}
	if ageGroup == "" {
		return nil, errors.New("возрастная группа обязательна")
	}

	// Валидация уровня сложности
	validDifficulties := map[string]bool{
		"beginner":     true,
		"intermediate": true,
		"advanced":     true,
	}
	if difficulty == "" {
		difficulty = "beginner"
	}
	if !validDifficulties[difficulty] {
		return nil, errors.New("неверный уровень сложности")
	}

	// Создаем режим обучения
	mode := &models.LearningMode{
		Name:        name,
		Description: description,
		Category:    category,
		AgeGroup:    ageGroup,
		Difficulty:  difficulty,
		IsActive:    true,
	}

	if err := s.learningModeRepo.Create(mode); err != nil {
		return nil, err
	}

	return mode, nil
}

// GetLearningModeByID возвращает режим обучения по ID
func (s *LearningModeService) GetLearningModeByID(id uint) (*models.LearningMode, error) {
	if id == 0 {
		return nil, errors.New("неверный ID режима обучения")
	}
	return s.learningModeRepo.FindByID(id)
}

// GetAllLearningModes возвращает список режимов обучения с фильтрацией
func (s *LearningModeService) GetAllLearningModes(category, ageGroup string, isActive *bool, page, limit int) ([]models.LearningMode, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	return s.learningModeRepo.FindAll(category, ageGroup, isActive, limit, offset)
}

// GetLearningModesByCategory возвращает режимы обучения по категории
func (s *LearningModeService) GetLearningModesByCategory(category string) ([]models.LearningMode, error) {
	if category == "" {
		return nil, errors.New("категория не может быть пустой")
	}
	return s.learningModeRepo.FindByCategory(category)
}

// GetLearningModesByAgeGroup возвращает режимы обучения по возрастной группе
func (s *LearningModeService) GetLearningModesByAgeGroup(ageGroup string) ([]models.LearningMode, error) {
	if ageGroup == "" {
		return nil, errors.New("возрастная группа не может быть пустой")
	}
	return s.learningModeRepo.FindByAgeGroup(ageGroup)
}

// UpdateLearningMode обновляет данные режима обучения
func (s *LearningModeService) UpdateLearningMode(id uint, name, description, category, ageGroup, difficulty string) (*models.LearningMode, error) {
	// Находим режим обучения
	mode, err := s.learningModeRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if mode == nil {
		return nil, errors.New("режим обучения не найден")
	}

	// Валидация
	if name != "" {
		mode.Name = name
	}
	if description != "" {
		mode.Description = description
	}
	if category != "" {
		mode.Category = category
	}
	if ageGroup != "" {
		mode.AgeGroup = ageGroup
	}
	if difficulty != "" {
		validDifficulties := map[string]bool{
			"beginner":     true,
			"intermediate": true,
			"advanced":     true,
		}
		if !validDifficulties[difficulty] {
			return nil, errors.New("неверный уровень сложности")
		}
		mode.Difficulty = difficulty
	}

	// Сохраняем изменения
	if err := s.learningModeRepo.Update(mode); err != nil {
		return nil, err
	}

	return mode, nil
}

// ActivateLearningMode активирует режим обучения
func (s *LearningModeService) ActivateLearningMode(id uint) error {
	mode, err := s.learningModeRepo.FindByID(id)
	if err != nil {
		return err
	}
	if mode == nil {
		return errors.New("режим обучения не найден")
	}

	mode.IsActive = true
	return s.learningModeRepo.Update(mode)
}

// DeactivateLearningMode деактивирует режим обучения
func (s *LearningModeService) DeactivateLearningMode(id uint) error {
	mode, err := s.learningModeRepo.FindByID(id)
	if err != nil {
		return err
	}
	if mode == nil {
		return errors.New("режим обучения не найден")
	}

	mode.IsActive = false
	return s.learningModeRepo.Update(mode)
}

// DeleteLearningMode удаляет режим обучения (мягкое удаление)
func (s *LearningModeService) DeleteLearningMode(id uint) error {
	if id == 0 {
		return errors.New("неверный ID режима обучения")
	}

	// Проверяем, есть ли связанные материалы
	materials, err := s.materialRepo.FindByLearningModeID(id, nil)
	if err != nil {
		return err
	}
	if len(materials) > 0 {
		return errors.New("нельзя удалить режим обучения с существующими материалами")
	}

	return s.learningModeRepo.Delete(id)
}

// GetLearningModeWithProgress возвращает режим обучения с прогрессом пользователя
func (s *LearningModeService) GetLearningModeWithProgress(modeID, userID uint) (map[string]interface{}, error) {
	// Получаем режим обучения
	mode, err := s.learningModeRepo.FindByID(modeID)
	if err != nil {
		return nil, err
	}
	if mode == nil {
		return nil, errors.New("режим обучения не найден")
	}

	// Получаем материалы
	isActive := true
	materials, err := s.materialRepo.FindByLearningModeID(modeID, &isActive)
	if err != nil {
		return nil, err
	}

	// Получаем прогресс пользователя
	progress, err := s.progressRepo.FindUserProgressInMode(userID, modeID)
	if err != nil {
		return nil, err
	}

	// Создаем карту прогресса для быстрого доступа
	progressMap := make(map[uint]*models.LearningProgress)
	for i := range progress {
		if progress[i].MaterialID != nil {
			progressMap[*progress[i].MaterialID] = &progress[i]
		}
	}

	// Добавляем информацию о прогрессе к каждому материалу
	materialsWithProgress := make([]map[string]interface{}, len(materials))
	for i, material := range materials {
		materialData := map[string]interface{}{
			"id":              material.ID,
			"title":           material.Title,
			"description":     material.Description,
			"material_type":   material.MaterialType,
			"difficulty":      material.Difficulty,
			"estimated_time":  material.EstimatedTime,
			"points":          material.Points,
			"order_index":     material.OrderIndex,
		}

		if prog, exists := progressMap[material.ID]; exists {
			materialData["progress"] = map[string]interface{}{
				"status":              prog.Status,
				"score":               prog.Score,
				"max_score":           prog.MaxScore,
				"progress_percentage": prog.GetProgressPercentage(),
				"time_spent":          prog.TimeSpent,
				"attempts_count":      prog.AttemptsCount,
				"completed":           prog.IsCompleted(),
			}
		} else {
			materialData["progress"] = map[string]interface{}{
				"status":              "not_started",
				"score":               0,
				"max_score":           0,
				"progress_percentage": 0.0,
				"time_spent":          0,
				"attempts_count":      0,
				"completed":           false,
			}
		}

		materialsWithProgress[i] = materialData
	}

	return map[string]interface{}{
		"mode":      mode,
		"materials": materialsWithProgress,
	}, nil
}