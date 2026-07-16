package config

import (
	"os"
	"strconv"
)

// Config menyimpan semua konfigurasi aplikasi.
// Nilainya diambil dari environment variables, dengan fallback ke nilai default.
type Config struct {
	// Server
	ServerPort string

	// Redis
	RedisAddr     string
	RedisPassword string
	RedisDB       int

	// App
	GinMode string
}

// Load membaca konfigurasi dari environment variables.
// Jika env var tidak di-set, digunakan nilai default.
func Load() *Config {
	return &Config{
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvInt("REDIS_DB", 0),
		GinMode:       getEnv("GIN_MODE", "debug"),
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}
