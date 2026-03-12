package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type RateLimitConfig struct {
	IPRequestsPerSecond    int
	TokenRequestsPerSecond int
	BlockDuration          time.Duration
}

type Config struct {
	HTTPPort  string
	Redis     RedisConfig
	RateLimit RateLimitConfig
}

func Load() (Config, error) {
	_ = godotenv.Load()

	httpPort := getEnv("HTTP_PORT", "8080")

	redisAddr := getEnv("REDIS_ADDR", "redis:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")
	redisDBStr := getEnv("REDIS_DB", "0")
	redisDB, err := strconv.Atoi(redisDBStr)
	if err != nil {
		return Config{}, fmt.Errorf("invalid REDIS_DB value: %w", err)
	}

	ipLimitStr := getEnv("RATE_LIMIT_IP", "10")
	ipLimit, err := strconv.Atoi(ipLimitStr)
	if err != nil {
		return Config{}, fmt.Errorf("invalid RATE_LIMIT_IP value: %w", err)
	}

	tokenLimitStr := getEnv("RATE_LIMIT_TOKEN", "100")
	tokenLimit, err := strconv.Atoi(tokenLimitStr)
	if err != nil {
		return Config{}, fmt.Errorf("invalid RATE_LIMIT_TOKEN value: %w", err)
	}

	blockSecondsStr := getEnv("BLOCK_DURATION_SECONDS", "300")
	blockSeconds, err := strconv.Atoi(blockSecondsStr)
	if err != nil {
		return Config{}, fmt.Errorf("invalid BLOCK_DURATION_SECONDS value: %w", err)
	}

	return Config{
		HTTPPort: httpPort,
		Redis: RedisConfig{
			Addr:     redisAddr,
			Password: redisPassword,
			DB:       redisDB,
		},
		RateLimit: RateLimitConfig{
			IPRequestsPerSecond:    ipLimit,
			TokenRequestsPerSecond: tokenLimit,
			BlockDuration:          time.Duration(blockSeconds) * time.Second,
		},
	}, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

