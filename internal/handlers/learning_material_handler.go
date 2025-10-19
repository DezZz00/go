package handlers

import (
	"net/http"
	"strconv"
	"family/internal/services"

	"github.com/gin-gonic/gin"
)

// LearningMaterialHandler обрабатывает HTTP запросы для учебных материалов
type LearningMaterialHandler struct {
	learningMaterialService *services.LearningMaterialService
}

// NewLearningMaterialHandler создает новый экземпляр хендлера
func NewLearningMaterialHandler(learningMaterialService *services.LearningMaterialService) *LearningMaterialHandler {
	return &LearningMaterialHandler{learningMaterialService: learningMaterialService}
}

// CreateLearningMaterial обрабатывает запрос на создание учебного материала
func (h *LearningMaterialHandler) CreateLearningMaterial(c *gin.Context) {
	var request struct {
		LearningModeID uint   `json:"learning_mode_id" binding:"required"`
		Title          string `json:"title" binding:"required,min=2,max=200"`
		Description    string `json:"description"`
		Content        string `json:"content"`
		MaterialType   string `json:"material_type" binding:"required"`
		Difficulty     int    `json:"difficulty"`
		EstimatedTime  int    `json:"estimated_time"`
		Points         int    `json:"points"`
		OrderIndex     int    `json:"order_index"`
		MediaURL       string `json:"media_url"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	material, err := h.learningMaterialService.CreateLearningMaterial(
		request.LearningModeID,
		request.Title,
		request.Description,
		request.Content,
		request.MaterialType,
		request.Difficulty,
		request.EstimatedTime,
		request.Points,
		request.OrderIndex,
		request.MediaURL,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":          "Учебный материал создан успешно",
		"learning_material": material,
	})
}

// GetLearningMaterial обрабатывает запрос на получение учебного материала по ID
func (h *LearningMaterialHandler) GetLearningMaterial(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID материала"})
		return
	}

	material, err := h.learningMaterialService.GetLearningMaterialByID(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if material == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Материал не найден"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"learning_material": material})
}

// GetMaterialsByLearningMode обрабатывает запрос на получение материалов для режима обучения
func (h *LearningMaterialHandler) GetMaterialsByLearningMode(c *gin.Context) {
	modeIDStr := c.Param("mode_id")
	modeID, err := strconv.ParseUint(modeIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID режима обучения"})
		return
	}

	includeInactive, _ := strconv.ParseBool(c.DefaultQuery("include_inactive", "false"))

	materials, err := h.learningMaterialService.GetMaterialsByLearningMode(uint(modeID), includeInactive)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"learning_materials": materials})
}

// GetAllLearningMaterials обрабатывает запрос на получение всех учебных материалов
func (h *LearningMaterialHandler) GetAllLearningMaterials(c *gin.Context) {
	// Параметры фильтрации
	var learningModeID *uint
	if modeIDStr := c.Query("learning_mode_id"); modeIDStr != "" {
		if id, err := strconv.ParseUint(modeIDStr, 10, 32); err == nil {
			modeID := uint(id)
			learningModeID = &modeID
		}
	}

	materialType := c.Query("material_type")

	var difficulty *int
	if diffStr := c.Query("difficulty"); diffStr != "" {
		if diff, err := strconv.Atoi(diffStr); err == nil {
			difficulty = &diff
		}
	}

	includeInactive, _ := strconv.ParseBool(c.DefaultQuery("include_inactive", "false"))

	// Параметры пагинации
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	materials, err := h.learningMaterialService.GetAllLearningMaterials(
		learningModeID,
		materialType,
		difficulty,
		includeInactive,
		page,
		limit,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"learning_materials": materials,
		"page":               page,
		"limit":              limit,
	})
}

// UpdateLearningMaterial обрабатывает запрос на обновление учебного материала
func (h *LearningMaterialHandler) UpdateLearningMaterial(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID материала"})
		return
	}

	var request struct {
		Title         string `json:"title"`
		Description   string `json:"description"`
		Content       string `json:"content"`
		MaterialType  string `json:"material_type"`
		Difficulty    int    `json:"difficulty"`
		EstimatedTime int    `json:"estimated_time"`
		Points        int    `json:"points"`
		OrderIndex    int    `json:"order_index"`
		MediaURL      string `json:"media_url"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	material, err := h.learningMaterialService.UpdateLearningMaterial(
		uint(id),
		request.Title,
		request.Description,
		request.Content,
		request.MaterialType,
		request.Difficulty,
		request.EstimatedTime,
		request.Points,
		request.OrderIndex,
		request.MediaURL,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":           "Материал обновлен успешно",
		"learning_material": material,
	})
}

// ReorderMaterials обрабатывает запрос на изменение порядка материалов
func (h *LearningMaterialHandler) ReorderMaterials(c *gin.Context) {
	modeIDStr := c.Param("mode_id")
	modeID, err := strconv.ParseUint(modeIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID режима обучения"})
		return
	}

	var request struct {
		MaterialIDs []uint `json:"material_ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.learningMaterialService.ReorderMaterials(uint(modeID), request.MaterialIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Порядок материалов обновлен успешно"})
}

// GetNextMaterial обрабатывает запрос на получение следующего материала
func (h *LearningMaterialHandler) GetNextMaterial(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID материала"})
		return
	}

	nextMaterial, err := h.learningMaterialService.GetNextMaterial(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if nextMaterial == nil {
		c.JSON(http.StatusOK, gin.H{
			"message":         "Следующий материал не найден",
			"next_material":   nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"next_material": nextMaterial})
}

// GetPreviousMaterial обрабатывает запрос на получение предыдущего материала
func (h *LearningMaterialHandler) GetPreviousMaterial(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID материала"})
		return
	}

	prevMaterial, err := h.learningMaterialService.GetPreviousMaterial(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if prevMaterial == nil {
		c.JSON(http.StatusOK, gin.H{
			"message":           "Предыдущий материал не найден",
			"previous_material": nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"previous_material": prevMaterial})
}

// ActivateLearningMaterial обрабатывает запрос на активацию материала
func (h *LearningMaterialHandler) ActivateLearningMaterial(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID материала"})
		return
	}

	if err := h.learningMaterialService.ActivateLearningMaterial(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Материал активирован успешно"})
}

// DeactivateLearningMaterial обрабатывает запрос на деактивацию материала
func (h *LearningMaterialHandler) DeactivateLearningMaterial(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID материала"})
		return
	}

	if err := h.learningMaterialService.DeactivateLearningMaterial(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Материал деактивирован успешно"})
}

// DeleteLearningMaterial обрабатывает запрос на удаление материала
func (h *LearningMaterialHandler) DeleteLearningMaterial(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID материала"})
		return
	}

	if err := h.learningMaterialService.DeleteLearningMaterial(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Материал удален успешно"})
}

// GetMaterialWithProgress обрабатывает запрос на получение материала с прогрессом пользователя
func (h *LearningMaterialHandler) GetMaterialWithProgress(c *gin.Context) {
	materialIDStr := c.Param("id")
	materialID, err := strconv.ParseUint(materialIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID материала"})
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

	result, err := h.learningMaterialService.GetMaterialWithProgress(uint(materialID), uint(userID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}