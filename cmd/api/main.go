package main

import (
	"log"
	"family/internal/config"
	"family/internal/database"
	"family/internal/handlers"
	"family/internal/repositories"
	"family/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Загружаем конфигурацию
	cfg := config.LoadConfig()

	// Подключаемся к базе данных
	if err := database.Connect(cfg); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Запускаем миграции
	if err := database.RunMigrations(); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Инициализируем слои приложения (Dependency Injection)
	userRepo := repositories.NewUserRepository(database.GetDB())
	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	// Инициализируем компоненты для режима обучения
	learningModeRepo := repositories.NewLearningModeRepository(database.GetDB())
	learningMaterialRepo := repositories.NewLearningMaterialRepository(database.GetDB())
	learningProgressRepo := repositories.NewLearningProgressRepository(database.GetDB())

	learningModeService := services.NewLearningModeService(learningModeRepo, learningMaterialRepo, learningProgressRepo)
	learningMaterialService := services.NewLearningMaterialService(learningMaterialRepo, learningModeRepo, learningProgressRepo)
	learningProgressService := services.NewLearningProgressService(learningProgressRepo, learningMaterialRepo, learningModeRepo, userRepo)

	learningModeHandler := handlers.NewLearningModeHandler(learningModeService)
	learningMaterialHandler := handlers.NewLearningMaterialHandler(learningMaterialService)
	learningProgressHandler := handlers.NewLearningProgressHandler(learningProgressService)

	// Настраиваем роутер
	router := gin.Default()

	// Группа маршрутов для пользователей
	userRoutes := router.Group("/users")
	{
		userRoutes.POST("", userHandler.CreateUser)          // CREATE
		userRoutes.GET("", userHandler.GetAllUsers)          // READ ALL
		userRoutes.GET("/:id", userHandler.GetUser)          // READ ONE
		userRoutes.PUT("/:id", userHandler.UpdateUser)       // UPDATE
		userRoutes.DELETE("/:id", userHandler.DeleteUser)    // DELETE
	}

	// Группа маршрутов для режимов обучения
	learningModeRoutes := router.Group("/learning-modes")
	{
		learningModeRoutes.POST("", learningModeHandler.CreateLearningMode)                           // Создать режим обучения
		learningModeRoutes.GET("", learningModeHandler.GetAllLearningModes)                          // Получить все режимы
		learningModeRoutes.GET("/:id", learningModeHandler.GetLearningMode)                          // Получить режим по ID
		learningModeRoutes.GET("/:id/with-progress", learningModeHandler.GetLearningModeWithProgress) // Получить режим с прогрессом
		learningModeRoutes.GET("/category/:category", learningModeHandler.GetLearningModesByCategory) // Получить по категории
		learningModeRoutes.GET("/age-group/:age_group", learningModeHandler.GetLearningModesByAgeGroup) // Получить по возрасту
		learningModeRoutes.PUT("/:id", learningModeHandler.UpdateLearningMode)                       // Обновить режим
		learningModeRoutes.PUT("/:id/activate", learningModeHandler.ActivateLearningMode)            // Активировать режим
		learningModeRoutes.PUT("/:id/deactivate", learningModeHandler.DeactivateLearningMode)        // Деактивировать режим
		learningModeRoutes.DELETE("/:id", learningModeHandler.DeleteLearningMode)                    // Удалить режим
	}

	// Группа маршрутов для учебных материалов
	learningMaterialRoutes := router.Group("/learning-materials")
	{
		learningMaterialRoutes.POST("", learningMaterialHandler.CreateLearningMaterial)                    // Создать материал
		learningMaterialRoutes.GET("", learningMaterialHandler.GetAllLearningMaterials)                   // Получить все материалы
		learningMaterialRoutes.GET("/:id", learningMaterialHandler.GetLearningMaterial)                   // Получить материал по ID
		learningMaterialRoutes.GET("/:id/with-progress", learningMaterialHandler.GetMaterialWithProgress) // Получить материал с прогрессом
		learningMaterialRoutes.GET("/mode/:mode_id", learningMaterialHandler.GetMaterialsByLearningMode)  // Получить материалы по режиму
		learningMaterialRoutes.GET("/:id/next", learningMaterialHandler.GetNextMaterial)                  // Получить следующий материал
		learningMaterialRoutes.GET("/:id/previous", learningMaterialHandler.GetPreviousMaterial)          // Получить предыдущий материал
		learningMaterialRoutes.PUT("/:id", learningMaterialHandler.UpdateLearningMaterial)                // Обновить материал
		learningMaterialRoutes.PUT("/mode/:mode_id/reorder", learningMaterialHandler.ReorderMaterials)    // Изменить порядок материалов
		learningMaterialRoutes.PUT("/:id/activate", learningMaterialHandler.ActivateLearningMaterial)     // Активировать материал
		learningMaterialRoutes.PUT("/:id/deactivate", learningMaterialHandler.DeactivateLearningMaterial) // Деактивировать материал
		learningMaterialRoutes.DELETE("/:id", learningMaterialHandler.DeleteLearningMaterial)             // Удалить материал
	}

	// Группа маршрутов для прогресса обучения
	learningProgressRoutes := router.Group("/learning-progress")
	{
		learningProgressRoutes.POST("/start-mode", learningProgressHandler.StartLearningMode)                        // Начать режим обучения
		learningProgressRoutes.POST("/start-material", learningProgressHandler.StartMaterial)                       // Начать изучение материала
		learningProgressRoutes.PUT("/update", learningProgressHandler.UpdateProgress)                               // Обновить прогресс
		learningProgressRoutes.PUT("/complete", learningProgressHandler.CompleteMaterial)                           // Завершить материал
		learningProgressRoutes.PUT("/reset", learningProgressHandler.ResetProgress)                                 // Сбросить прогресс
		learningProgressRoutes.PUT("/notes", learningProgressHandler.AddNotes)                                      // Добавить заметки
		learningProgressRoutes.GET("/user/:user_id", learningProgressHandler.GetUserProgress)                       // Получить прогресс пользователя
		learningProgressRoutes.GET("/user/:user_id/mode/:mode_id", learningProgressHandler.GetUserProgressInMode)   // Получить прогресс в режиме
		learningProgressRoutes.GET("/user/:user_id/stats", learningProgressHandler.GetUserStats)                    // Получить статистику пользователя
		learningProgressRoutes.GET("/user/:user_id/mode/:mode_id/completed", learningProgressHandler.GetCompletedMaterials) // Получить завершенные материалы
		learningProgressRoutes.GET("/mode/:mode_id/stats", learningProgressHandler.GetLearningModeStats)            // Получить статистику режима
		learningProgressRoutes.GET("/mode/:mode_id/recommended", learningProgressHandler.GetRecommendedMaterial)    // Получить рекомендуемый материал
	}

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "OK"})
	})

	// Запускаем сервер
	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}