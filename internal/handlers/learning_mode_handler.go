package handlers

import (
	"net/http"
	"strconv"
	"family/internal/services"

	"github.com/gin-gonic/gin"
)

// LearningModeHandler обрабатывает HTTP запросы для режимов обучения
type LearningModeHandler struct {
	learningModeService *services.LearningModeService
}

// NewLearningModeHandler создает новый экземпляр хендлера
func NewLearningModeHandler(learningModeService *services.LearningModeService) *LearningModeHandler {
	return &LearningModeHandler{learningModeService: learningModeService}
}

// CreateLearningMode обрабатывает запрос на создание режима обучения
func (h *LearningModeHandler) CreateLearningMode(c *gin.Context) {
	var request struct {
		Name        string `json:"name" binding:"required,min=2,max=100"`
		Description string `json:"description"`
		Category    string `json:"category" binding:"required,min=2,max=50"`
		AgeGroup    string `json:"age_group" binding:"required,min=3,max=20"`
		Difficulty  string `json:"difficulty"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mode, err := h.learningModeService.CreateLearningMode(
		request.Name,
		request.Description,
		request.Category,
		request.AgeGroup,
		request.Difficulty,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":       "Режим обучения создан успешно",
		"learning_mode": mode,
	})
}

// GetLearningMode обрабатывает запрос на получение режима обучения по ID
func (h *LearningModeHandler) GetLearningMode(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID режима обучения"})
		return
	}

	mode, err := h.learningModeService.GetLearningModeByID(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if mode == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Режим обучения не найден"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"learning_mode": mode})
}

// GetAllLearningModes обрабатывает запрос на получение всех режимов обучения
func (h *LearningModeHandler) GetAllLearningModes(c *gin.Context) {
	// Параметры фильтрации
	category := c.Query("category")
	ageGroup := c.Query("age_group")
	
	var isActive *bool
	if activeStr := c.Query("is_active"); activeStr != "" {
		if active, err := strconv.ParseBool(activeStr); err == nil {
			isActive = &active
		}
	}

	// Параметры пагинации
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	modes, err := h.learningModeService.GetAllLearningModes(category, ageGroup, isActive, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"learning_modes": modes,
		"page":           page,
		"limit":          limit,
	})
}

// GetLearningModesByCategory обрабатывает запрос на получение режимов по категории
func (h *LearningModeHandler) GetLearningModesByCategory(c *gin.Context) {
	category := c.Param("category")
	if category == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Категория не может быть пустой"})
		return
	}

	modes, err := h.learningModeService.GetLearningModesByCategory(category)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"learning_modes": modes})
}

// GetLearningModesByAgeGroup обрабатывает запрос на получение режимов по возрастной группе
func (h *LearningModeHandler) GetLearningModesByAgeGroup(c *gin.Context) {
	ageGroup := c.Param("age_group")
	if ageGroup == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Возрастная группа не может быть пустой"})
		return
	}

	modes, err := h.learningModeService.GetLearningModesByAgeGroup(ageGroup)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"learning_modes": modes})
}

// UpdateLearningMode обрабатывает запрос на обновление режима обучения
func (h *LearningModeHandler) UpdateLearningMode(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID режима обучения"})
		return
	}

	var request struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Category    string `json:"category"`
		AgeGroup    string `json:"age_group"`
		Difficulty  string `json:"difficulty"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mode, err := h.learningModeService.UpdateLearningMode(
		uint(id),
		request.Name,
		request.Description,
		request.Category,
		request.AgeGroup,
		request.Difficulty,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Режим обучения обновлен успешно",
		"learning_mode": mode,
	})
}

// ActivateLearningMode обрабатывает запрос на активацию режима обучения
func (h *LearningModeHandler) ActivateLearningMode(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID режима обучения"})
		return
	}

	if err := h.learningModeService.ActivateLearningMode(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Режим обучения активирован успешно"})
}

// DeactivateLearningMode обрабатывает запрос на деактивацию режима обучения
func (h *LearningModeHandler) DeactivateLearningMode(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID режима обучения"})
		return
	}

	if err := h.learningModeService.DeactivateLearningMode(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Режим обучения деактивирован успешно"})
}

// DeleteLearningMode обрабатывает запрос на удаление режима обучения
func (h *LearningModeHandler) DeleteLearningMode(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID режима обучения"})
		return
	}

	if err := h.learningModeService.DeleteLearningMode(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Режим обучения удален успешно"})
}

// GetLearningModeWithProgress обрабатывает запрос на получение режима обучения с прогрессом пользователя
func (h *LearningModeHandler) GetLearningModeWithProgress(c *gin.Context) {
	modeIDStr := c.Param("id")
	modeID, err := strconv.ParseUint(modeIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID режима обучения"})
		return
	}

	userIDStr := c.Query("user_id")
	if userIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID пользователя обязателен"})
		return
	}
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID пользователя"})
		return
	}

	result, err := h.learningModeService.GetLearningModeWithProgress(uint(modeID), uint(userID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}