package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Настройки конфигурации сервиса
type Config struct {
	DBURL      string
	ServerPort string
}

// Читает конфигурацию из переменных окружения
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		fmt.Println(".env file not found")
	}

	getENV := func(key string) (string, error) {
		v := os.Getenv(key)
		if v == "" {
			return "", fmt.Errorf("%s is required", key)
		}
		return v, nil
	}

	dbUser, err := getENV("DB_USER")
	if err != nil {
		return nil, err
	}

	dbPass, err := getENV("DB_PASSWORD")
	if err != nil {
		return nil, err
	}

	dbHost, err := getENV("DB_HOST")
	if err != nil {
		return nil, err
	}

	dbPort, err := getENV("DB_PORT")
	if err != nil {
		return nil, err
	}

	dbName, err := getENV("DB_NAME")
	if err != nil {
		return nil, err
	}

	dbSSLMode := os.Getenv("DB_SSLMODE")
	if dbSSLMode == "" {
		dbSSLMode = "disable"
	}

	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "8080"
	}

	dbURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		dbUser, dbPass, dbHost, dbPort, dbName, dbSSLMode,
	)

	return &Config{
		DBURL:      dbURL,
		ServerPort: serverPort,
	}, nil
}
