package config

import "os"

type Config struct {
	Port         string
	DatabasePath string
}

// Load returns Port and DatabasePath.
// If environment variables are empty, it uses defaults:
//
// 8080 (for Port), data/movies.db (for DatabasePath).
func Load() Config {
	return Config{
		Port:         getEnv("PORT", "8080"),
		DatabasePath: getEnv("DATABASE_PATH", "data/movies.db"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
