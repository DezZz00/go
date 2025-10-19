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

	// Инициализируем слои приложения (Dependency Injection)
	userRepo := repositories.NewUserRepository(database.GetDB())
	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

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