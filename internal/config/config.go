package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config хранит все настройки сервиса
type Config struct {
	DBHost     string //Адрес БД
	DBPort     string //Порт БД
	DBUser     string //Логин для БД
	DBPassword string //Пароль для БД
	DBName     string //Имя БД
	DBSSLMode  string //Режим SSL
	ServerPort string //Порт, на котором будет работать сервер
}

// LoadConfig загружает настройки из .env файла
func LoadConfig() *Config {
	//Пробуем прочитать .env файл
	err := godotenv.Load()
	if err != nil {
		log.Println("Нет .env файла, используем переменные окружения")
	}

	//Берём значения из переменных окружения или ставим значения по умолчанию
	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_ESER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "subscription_db"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),
		ServerPort: getEnv("SERVER_PORT", "8080"),
	}
}

// getEnv берёт значение из переменной окружения или возвращает значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
