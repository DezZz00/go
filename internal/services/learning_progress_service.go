package services

import (
	"errors"
	"family/internal/models"
	"family/internal/repositories"
)

// LearningProgressService содержит бизнес-логику работы с прогрессом обучения
type LearningProgressService struct {
	progressRepo     *repositories.LearningProgressRepository
	materialRepo     *repositories.LearningMaterialRepository
	learningModeRepo *repositories.LearningModeRepository
	userRepo         *repositories.UserRepository
}

// NewLearningProgressService создает новый экземпляр сервиса
func NewLearningProgressService(
	progressRepo *repositories.LearningProgressRepository,
	materialRepo *repositories.LearningMaterialRepository,
	learningModeRepo *repositories.LearningModeRepository,
	userRepo *repositories.UserRepository,
) *LearningProgressService {
	return &LearningProgressService{
		progressRepo:     progressRepo,
		materialRepo:     materialRepo,
		learningModeRepo: learningModeRepo,
		userRepo:         userRepo,
	}
}

// StartLearningMode начинает изучение режима обучения для пользователя
func (s *LearningProgressService) StartLearningMode(userID, learningModeID uint) (*models.LearningProgress, error) {
	// Проверяем существование пользователя
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("пользователь не найден")
	}

	// Проверяем существование режима обучения
	mode, err := s.learningModeRepo.FindByID(learningModeID)
	if err != nil {
		return nil, err
	}
	if mode == nil {
		return nil, errors.New("режим обучения не найден")
	}
	if !mode.IsActive {
		return nil, errors.New("режим обучения неактивен")
	}

	// Проверяем, не начат ли уже этот режим
	existingProgress, err := s.progressRepo.FindByUserAndMode(userID, learningModeID)
	if err != nil {
		return nil, err
	}
	if existingProgress != nil {
		return existingProgress, nil // Возвращаем существующий прогресс
	}

	// Создаем новую запись прогресса для режима обучения
	progress := &models.LearningProgress{
		UserID:         userID,
		LearningModeID: learningModeID,
		Status:         "in_progress",
		Score:          0,
		MaxScore:       0,
		TimeSpent:      0,
		AttemptsCount:  0,
	}

	if err := s.progressRepo.Create(progress); err != nil {
		return nil, err
	}

	return progress, nil
}

// StartMaterial начинает изучение конкретного материала
func (s *LearningProgressService) StartMaterial(userID, materialID uint) (*models.LearningProgress, error) {
	// Проверяем существование материала
	material, err := s.materialRepo.FindByID(materialID)
	if err != nil {
		return nil, err
	}
	if material == nil {
		return nil, errors.New("материал не найден")
	}
	if !material.IsActive {
		return nil, errors.New("материал неактивен")
	}

	// Проверяем, не начат ли уже этот материал
	existingProgress, err := s.progressRepo.FindByUserAndMaterial(userID, materialID)
	if err != nil {
		return nil, err
	}
	if existingProgress != nil {
		// Увеличиваем счетчик попыток
		if err := s.progressRepo.IncrementAttempts(existingProgress.ID); err != nil {
			return nil, err
		}
		// Обновляем статус, если материал был завершен
		if existingProgress.Status == "completed" || existingProgress.Status == "failed" {
			if err := s.progressRepo.UpdateStatus(existingProgress.ID, "in_progress"); err != nil {
				return nil, err
			}
		}
		return existingProgress, nil
	}

	// Убеждаемся, что режим обучения тоже начат
	_, err = s.StartLearningMode(userID, material.LearningModeID)
	if err != nil {
		return nil, err
	}

	// Создаем новую запись прогресса для материала
	progress := &models.LearningProgress{
		UserID:         userID,
		LearningModeID: material.LearningModeID,
		MaterialID:     &materialID,
		Status:         "in_progress",
		Score:          0,
		MaxScore:       material.Points,
		TimeSpent:      0,
		AttemptsCount:  1,
	}

	if err := s.progressRepo.Create(progress); err != nil {
		return nil, err
	}

	return progress, nil
}

// UpdateProgress обновляет прогресс изучения материала
func (s *LearningProgressService) UpdateProgress(userID, materialID uint, score int, timeSpent int, status string) (*models.LearningProgress, error) {
	// Находим прогресс
	progress, err := s.progressRepo.FindByUserAndMaterial(userID, materialID)
	if err != nil {
		return nil, err
	}
	if progress == nil {
		return nil, errors.New("прогресс не найден")
	}

	// Валидация статуса
	validStatuses := map[string]bool{
		"not_started": true,
		"in_progress": true,
		"completed":   true,
		"failed":      true,
	}
	if !validStatuses[status] {
		return nil, errors.New("неверный статус")
	}

	// Обновляем прогресс
	if err := s.progressRepo.UpdateScore(progress.ID, score, progress.MaxScore, status); err != nil {
		return nil, err
	}

	// Добавляем время
	if timeSpent > 0 {
		if err := s.progressRepo.AddTimeSpent(progress.ID, timeSpent); err != nil {
			return nil, err
		}
	}

	// Получаем обновленный прогресс
	return s.progressRepo.FindByID(progress.ID)
}

// CompleteMaterial завершает изучение материала
func (s *LearningProgressService) CompleteMaterial(userID, materialID uint, score int, timeSpent int) (*models.LearningProgress, error) {
	// Получаем материал для проверки максимального балла
	material, err := s.materialRepo.FindByID(materialID)
	if err != nil {
		return nil, err
	}
	if material == nil {
		return nil, errors.New("материал не найден")
	}

	// Определяем статус на основе балла
	status := "completed"
	if score < material.Points/2 { // Если набрано менее 50% баллов
		status = "failed"
	}

	return s.UpdateProgress(userID, materialID, score, timeSpent, status)
}

// GetUserProgress возвращает весь прогресс пользователя
func (s *LearningProgressService) GetUserProgress(userID uint, page, limit int) ([]models.LearningProgress, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	return s.progressRepo.FindByUser(userID, limit, offset)
}

// GetUserProgressInMode возвращает прогресс пользователя в конкретном режиме обучения
func (s *LearningProgressService) GetUserProgressInMode(userID, learningModeID uint) ([]models.LearningProgress, error) {
	return s.progressRepo.FindUserProgressInMode(userID, learningModeID)
}

// GetUserStats возвращает статистику пользователя
func (s *LearningProgressService) GetUserStats(userID uint) (map[string]interface{}, error) {
	// Проверяем существование пользователя
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("пользователь не найден")
	}

	return s.progressRepo.GetUserStats(userID)
}

// GetLearningModeStats возвращает статистику по режиму обучения
func (s *LearningProgressService) GetLearningModeStats(learningModeID uint, page, limit int) ([]models.LearningProgress, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	return s.progressRepo.FindByLearningMode(learningModeID, limit, offset)
}

// GetCompletedMaterials возвращает завершенные материалы пользователя
func (s *LearningProgressService) GetCompletedMaterials(userID, learningModeID uint) ([]models.LearningProgress, error) {
	return s.progressRepo.FindCompletedMaterials(userID, learningModeID)
}

// ResetProgress сбрасывает прогресс пользователя по материалу
func (s *LearningProgressService) ResetProgress(userID, materialID uint) error {
	progress, err := s.progressRepo.FindByUserAndMaterial(userID, materialID)
	if err != nil {
		return err
	}
	if progress == nil {
		return errors.New("прогресс не найден")
	}

	// Сбрасываем прогресс
	progress.Status = "not_started"
	progress.Score = 0
	progress.TimeSpent = 0
	progress.AttemptsCount = 0
	progress.LastAttemptAt = nil
	progress.CompletedAt = nil
	progress.Notes = ""

	return s.progressRepo.Update(progress)
}

// AddNotes добавляет заметки к прогрессу
func (s *LearningProgressService) AddNotes(userID, materialID uint, notes string) error {
	progress, err := s.progressRepo.FindByUserAndMaterial(userID, materialID)
	if err != nil {
		return err
	}
	if progress == nil {
		return errors.New("прогресс не найден")
	}

	progress.Notes = notes
	return s.progressRepo.Update(progress)
}

// GetRecommendedMaterial возвращает рекомендуемый следующий материал для пользователя
func (s *LearningProgressService) GetRecommendedMaterial(userID, learningModeID uint) (*models.LearningMaterial, error) {
	// Получаем прогресс пользователя в режиме обучения
	progress, err := s.progressRepo.FindUserProgressInMode(userID, learningModeID)
	if err != nil {
		return nil, err
	}

	// Создаем карту завершенных материалов
	completedMaterials := make(map[uint]bool)
	for _, p := range progress {
		if p.MaterialID != nil && p.IsCompleted() {
			completedMaterials[*p.MaterialID] = true
		}
	}

	// Получаем все материалы режима обучения
	isActive := true
	materials, err := s.materialRepo.FindByLearningModeID(learningModeID, &isActive)
	if err != nil {
		return nil, err
	}

	// Находим первый незавершенный материал
	for _, material := range materials {
		if !completedMaterials[material.ID] {
			return &material, nil
		}
	}

	return nil, nil // Все материалы завершены
}