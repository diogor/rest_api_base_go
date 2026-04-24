package config

import (
	"os"
	"time"
)

type Settings struct {
	DatabaseURL          string
	JWTSecret            string
	JWTAlgorithm         string
	JWTExpirationMinutes int
}

func Load() *Settings {
	return &Settings{
		DatabaseURL:          getEnv("DATABASE_URL", "postgresql://postgres:postgres@localhost:5432/rest_api_base_go"),
		JWTSecret:            getEnv("JWT_SECRET", "303e8de54443c13663037c863e92d947aacc1abd0fcabbecbca8f67c9ea07912"),
		JWTAlgorithm:         getEnv("JWT_ALGORITHM", "HS256"),
		JWTExpirationMinutes: 15,
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

var settings *Settings

func init() {
	settings = Load()
}

func GetSettings() *Settings {
	return settings
}

func GetJWTExpiration() time.Duration {
	return time.Duration(GetSettings().JWTExpirationMinutes) * time.Minute
}
