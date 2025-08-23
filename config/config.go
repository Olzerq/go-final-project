package config

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
)

func GetPort() string {
	defaultPort := "7540"
	portEnv := os.Getenv("TODO_PORT")
	if portEnv == "" {
		return defaultPort
	}
	portNum, err := strconv.Atoi(portEnv)
	// Проверка на то что порт это число
	if err != nil {
		log.Printf("Ошибка: значение порта '%s' не является числом. Используется порт по умолчанию: %s",
			portEnv, defaultPort)
		return defaultPort
	}
	// Проверяем что порт находится в допустимом диапазоне
	if portNum < 1 || portNum > 65535 {
		log.Printf("Ошибка: значение порта '%d' должно быть в диапазоне от 1 до 65535. Используется порт по умолчанию: %s",
			portNum, defaultPort)
		return defaultPort

	}
	return portEnv
}

func GetWebDir() string {
	return filepath.Join(".", "web")
}

func GetDBFilePath() string {
	defaultPath := "scheduler.db"

	dbFileEnv := os.Getenv("TODO_DBFILE")
	if dbFileEnv == "" {
		return defaultPath
	}
	return dbFileEnv
}
