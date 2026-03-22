package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port            string
	DBURL           string
	JWTSecret       string
	JWTExpiryHours  int
	AllowedOrigins  string // comma-separated, default "*"
}

func Load() *Config {
	origins := os.Getenv("ALLOWED_ORIGINS")
	if origins == "" {
		origins = "*"
	}
	return &Config{
		Port:           getRequired("PORT"),
		DBURL:          getRequired("DB_URL"),
		JWTSecret:      getRequired("JWT_SECRET"),
		JWTExpiryHours: getRequiredInt("JWT_EXPIRY_HOURS"),
		AllowedOrigins: origins,
	}
}

func getRequired(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required environment variable %q is not set", key))
	}
	return v
}

func getRequiredInt(key string) int {
	v := getRequired(key)
	i, err := strconv.Atoi(v)
	if err != nil {
		panic(fmt.Sprintf("environment variable %q must be an integer, got %q", key, v))
	}
	return i
}
