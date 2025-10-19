package handlers

import (
	"net/http"
	"strconv"
	"family/internal/services"

	"github.com/gin-gonic/gin"
)

// LearningProgressHandler обрабатывает HTTP запросы для прогресса обучения
type LearningProgressHandler struct {
	learningProgressService *services.LearningProgressService
}

// NewLearningProgressHandler создает новый экземпляр хендлера
func NewLearningProgressHandler(learningProgressService *services.LearningProgressService) *LearningProgressHandler {
	return &LearningProgressHandler{learningProgressService: learningProgressService}
}

// StartLearningMode обрабатывает запрос на начало изучения режима обучения
func (h *LearningProgressHandler) StartLearningMode(c *gin.Context) {
	var request struct {
		UserID         uint `json:"user_id" binding:"required"`
		LearningModeID uint `json:"learning_mode_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	progress, err := h.learningProgressService.StartLearningMode(request.UserID, request.LearningModeID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "Режим обучения начат успешно",
		"progress": progress,
	})
}

// StartMaterial обрабатывает запрос на начало изучения материала
func (h *LearningProgressHandler) StartMaterial(c *gin.Context) {
	var request struct {
		UserID     uint `json:"user_id" binding:"required"`
		MaterialID uint `json:"material_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	progress, err := h.learningProgressService.StartMaterial(request.UserID, request.MaterialID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "Изучение материала начато успешно",
		"progress": progress,
	})
}

// UpdateProgress обрабатывает запрос на обновление прогресса
func (h *LearningProgressHandler) UpdateProgress(c *gin.Context) {
	var request struct {
		UserID     uint   `json:"user_id" binding:"required"`
		MaterialID uint   `json:"material_id" binding:"required"`
		Score      int    `json:"score"`
		TimeSpent  int    `json:"time_spent"`
		Status     string `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	progress, err := h.learningProgressService.UpdateProgress(
		request.UserID,
		request.MaterialID,
		request.Score,
		request.TimeSpent,
		request.Status,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Прогресс обновлен успешно",
		"progress": progress,
	})
}

// CompleteMaterial обрабатывает запрос на завершение изучения материала
func (h *LearningProgressHandler) CompleteMaterial(c *gin.Context) {
	var request struct {
		UserID     uint `json:"user_id" binding:"required"`
		MaterialID uint `json:"material_id" binding:"required"`
		Score      int  `json:"score"`
		TimeSpent  int  `json:"time_spent"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	progress, err := h.learningProgressService.CompleteMaterial(
		request.UserID,
		request.MaterialID,
		request.Score,
		request.TimeSpent,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Материал завершен успешно",
		"progress": progress,
	})
}

// GetUserProgress обрабатывает запрос на получение прогресса пользователя
func (h *LearningProgressHandler) GetUserProgress(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID пользователя"})
		return
	}

	// Параметры пагинации
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	progress, err := h.learningProgressService.GetUserProgress(uint(userID), page, limit)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"progress": progress,
		"page":     page,
		"limit":    limit,
	})
}

// GetUserProgressInMode обрабатывает запрос на получение прогресса пользователя в режиме обучения
func (h *LearningProgressHandler) GetUserProgressInMode(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID пользователя"})
		return
	}

	modeIDStr := c.Param("mode_id")
	modeID, err := strconv.ParseUint(modeIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID режима обучения"})
		return
	}

	progress, err := h.learningProgressService.GetUserProgressInMode(uint(userID), uint(modeID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"progress": progress})
}

// GetUserStats обрабатывает запрос на получение статистики пользователя
func (h *LearningProgressHandler) GetUserStats(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID пользователя"})
		return
	}

	stats, err := h.learningProgressService.GetUserStats(uint(userID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// GetLearningModeStats обрабатывает запрос на получение статистики по режиму обучения
func (h *LearningProgressHandler) GetLearningModeStats(c *gin.Context) {
	modeIDStr := c.Param("mode_id")
	modeID, err := strconv.ParseUint(modeIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID режима обучения"})
		return
	}

	// Параметры пагинации
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	stats, err := h.learningProgressService.GetLearningModeStats(uint(modeID), page, limit)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"stats": stats,
		"page":  page,
		"limit": limit,
	})
}

// GetCompletedMaterials обрабатывает запрос на получение завершенных материалов
func (h *LearningProgressHandler) GetCompletedMaterials(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID пользователя"})
		return
	}

	modeIDStr := c.Param("mode_id")
	modeID, err := strconv.ParseUint(modeIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID режима обучения"})
		return
	}

	materials, err := h.learningProgressService.GetCompletedMaterials(uint(userID), uint(modeID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"completed_materials": materials})
}

// ResetProgress обрабатывает запрос на сброс прогресса
func (h *LearningProgressHandler) ResetProgress(c *gin.Context) {
	var request struct {
		UserID     uint `json:"user_id" binding:"required"`
		MaterialID uint `json:"material_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.learningProgressService.ResetProgress(request.UserID, request.MaterialID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Прогресс сброшен успешно"})
}

// AddNotes обрабатывает запрос на добавление заметок к прогрессу
func (h *LearningProgressHandler) AddNotes(c *gin.Context) {
	var request struct {
		UserID     uint   `json:"user_id" binding:"required"`
		MaterialID uint   `json:"material_id" binding:"required"`
		Notes      string `json:"notes"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.learningProgressService.AddNotes(request.UserID, request.MaterialID, request.Notes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Заметки добавлены успешно"})
}

// GetRecommendedMaterial обрабатывает запрос на получение рекомендуемого материала
func (h *LearningProgressHandler) GetRecommendedMaterial(c *gin.Context) {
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

	modeIDStr := c.Param("mode_id")
	modeID, err := strconv.ParseUint(modeIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID режима обучения"})
		return
	}

	material, err := h.learningProgressService.GetRecommendedMaterial(uint(userID), uint(modeID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if material == nil {
		c.JSON(http.StatusOK, gin.H{
			"message":              "Все материалы завершены",
			"recommended_material": nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"recommended_material": material})
}