// Package config - Maneja toda la configuración de la aplicación
// Centraliza la lectura de variables de entorno y valores por defecto
package config

import (
	"os"      // Paquete estándar para interactuar con el sistema operativo
	"strconv" // Paquete para convertir strings a otros tipos
)

// Config - Estructura que contiene toda la configuración de la aplicación
type Config struct {
	ServerPort  string // Puerto donde escuchará el servidor HTTP
	DatabaseURL string // URL de conexión a PostgreSQL
	LogLevel    string // Nivel de logging: debug, info, warn, error
	Environment string // Entorno: development, staging, production
}

// Load - Carga la configuración desde variables de entorno
func Load() *Config {
	return &Config{
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@db:5432/irrigation?sslmode=disable"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		Environment: getEnv("ENVIRONMENT", "development"),
	}
}

// getEnv - Obtiene variable de entorno o retorna valor por defecto
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvAsInt - Obtiene variable de entorno como entero
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}
