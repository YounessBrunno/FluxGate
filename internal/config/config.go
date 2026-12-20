package config


import (
	"github.com/joho/godotenv"
	"os"
	"fmt"
	"strconv"
	"strings"
)


type Config struct {
 	ServerPort string
	ProxyPort string
	Host string
	MaxConcurrentRequests int
	RefillRate int
	MaxTokens int
	QueueCapacity int
}


func Load() (Config, error) {

	_ = godotenv.Load(".env.local", ".env")

    serverPort := stringFromEnv("SERVER_PORT", "9000")
	proxyPort := stringFromEnv("PROXY_PORT", "8080")
	host := stringFromEnv("HOST", "localhost")
	maxConcurrentRequests, err := intFromEnv("MAX_CONCURRENT_REQUESTS", 10)
	if err != nil {
		return Config{}, fmt.Errorf("failed to parse MAX_CONCURRENT_REQUESTS: %w", err)
	}

	refillRate, err := intFromEnv("REFILL_RATE", 2)
	if err != nil {
		return Config{}, fmt.Errorf("failed to parse REFILL_RATE: %w", err)
	}

	maxTokens, err := intFromEnv("MAX_TOKENS", 10)
	if err != nil {
		return Config{}, fmt.Errorf("failed to parse MAX_TOKENS: %w", err)
	}

	queueCapacity, err := intFromEnv("QUEUE_CAPACITY", 100)
	if err != nil {
		return Config{}, fmt.Errorf("failed to parse QUEUE_CAPACITY: %w", err)
	}

	return Config{
		ServerPort: serverPort,
		ProxyPort: proxyPort,
		Host: host,
		MaxConcurrentRequests: maxConcurrentRequests,
		RefillRate: refillRate,
		MaxTokens: maxTokens,
		QueueCapacity: queueCapacity,
	}, nil
}

func stringFromEnv(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	return value
}

func intFromEnv(key string, fallback int) (int, error) {
    value := strings.TrimSpace(os.Getenv(key))
    if value == "" {
        return fallback, nil
    }

    parsed, err := strconv.Atoi(value)
    if err != nil {
        return 0, fmt.Errorf("parse %s: %w", key, err)
    }

    return parsed, nil
}