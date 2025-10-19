package config

import "os"

type Config struct {
	DatabaseUrl string
	ServerPort  string
}

func LoadConfig() *Config {
	return &Config{
		DatabaseUrl: os.Getenv("DATABASE_URL"),
		ServerPort: os.Getenv("POET"),
	}
}

// package config

// import (
// 	"os"
// )

// // Config хранит все конфигурации приложения
// type Config struct {
// 	DatabaseURL string
// 	ServerPort  string
// }

// // Load загружает конфигурацию из переменных окружения
// func Load() *Config {
// 	return &Config{
// 		DatabaseURL: getEnv("DATABASE_URL", "postgresql://root:root@localhost:5433/postgres?sslmode=disable"),
// 		ServerPort:  getEnv("SERVER_PORT", "8080"),
// 	}
// }

// // getEnv возвращает значение переменной окружения или значение по умолчанию
// func getEnv(key, defaultValue string) string {
// 	if value := os.Getenv(key); value != "" {
// 		return value
// 	}
// 	return defaultValue
// }
