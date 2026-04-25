package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	MySQLHost               string
	MySQLPort               int
	MySQLUser               string
	MySQLPassword           string
	MySQLDatabase           string
	AllowWrite              bool
	MySQLMultipleStatements bool
	MySQLMaxOpenConns       int
	QueryTimeout            time.Duration
}

func Load() (Config, error) {
	_ = godotenv.Load()

	port, err := getIntEnv("MYSQL_PORT", 3306)
	if err != nil {
		return Config{}, err
	}

	maxOpenConns, err := getIntEnv("MYSQL_MAX_OPEN_CONNS", 5)
	if err != nil {
		return Config{}, err
	}

	timeoutSeconds, err := getIntEnv("MYSQL_QUERY_TIMEOUT_SECONDS", 30)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		MySQLHost:               getEnv("MYSQL_HOST", "127.0.0.1"),
		MySQLPort:               port,
		MySQLUser:               os.Getenv("MYSQL_USER"),
		MySQLPassword:           os.Getenv("MYSQL_PASSWORD"),
		MySQLDatabase:           os.Getenv("MYSQL_DATABASE"),
		AllowWrite:              getBoolEnv("ALLOW_WRITE", false),
		MySQLMultipleStatements: getBoolEnv("MYSQL_MULTIPLE_STATEMENTS", false),
		MySQLMaxOpenConns:       maxOpenConns,
		QueryTimeout:            time.Duration(timeoutSeconds) * time.Second,
	}

	if cfg.MySQLUser == "" || cfg.MySQLPassword == "" || cfg.MySQLDatabase == "" {
		return Config{}, fmt.Errorf("missing required env: MYSQL_USER, MYSQL_PASSWORD, MYSQL_DATABASE")
	}

	return cfg, nil
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getIntEnv(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}

	return parsed, nil
}

func getBoolEnv(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	switch value {
	case "true", "TRUE", "1", "yes", "YES", "y", "Y":
		return true
	default:
		return false
	}
}
