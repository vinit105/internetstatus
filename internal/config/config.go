package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port           string
	Region         string
	LogLevel       string
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	IdleTimeout    time.Duration
	ShutdownTimeout time.Duration
	PingInterval   time.Duration
	MaxConnections int
	MaxHeaderBytes int
	RateLimitRPS   float64
	RateLimitBurst int
	EnableMetrics  bool
	EnableWS       bool
	Version        string
	RequestSizeBytes int64
}

func Load() (Config, error) {
	readTimeout, err := durationEnv("READ_TIMEOUT", 5*time.Second)
	if err != nil {
		return Config{}, err
	}
	writeTimeout, err := durationEnv("WRITE_TIMEOUT", 10*time.Second)
	if err != nil {
		return Config{}, err
	}
	idleTimeout, err := durationEnv("IDLE_TIMEOUT", 60*time.Second)
	if err != nil {
		return Config{}, err
	}
	shutdownTimeout, err := durationEnv("SHUTDOWN_TIMEOUT", 10*time.Second)
	if err != nil {
		return Config{}, err
	}
	pingInterval, err := durationEnv("PING_INTERVAL", 30*time.Second)
	if err != nil {
		return Config{}, err
	}
	maxConnections, err := intEnv("MAX_CONNECTIONS", 4096)
	if err != nil {
		return Config{}, err
	}
	maxHeaderBytes, err := intEnv("MAX_HEADER_BYTES", 1<<20)
	if err != nil {
		return Config{}, err
	}
	rateLimitRPS, err := floatEnv("RATE_LIMIT_RPS", 200)
	if err != nil {
		return Config{}, err
	}
	rateLimitBurst, err := intEnv("RATE_LIMIT_BURST", 400)
	if err != nil {
		return Config{}, err
	}
	enableMetrics, err := boolEnv("ENABLE_METRICS", true)
	if err != nil {
		return Config{}, err
	}
	enableWS, err := boolEnv("ENABLE_WS", true)
	if err != nil {
		return Config{}, err
	}
	requestSizeBytes, err := int64Env("MAX_REQUEST_SIZE_BYTES", 1<<20)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Port:            stringEnv("PORT", "8080"),
		Region:          stringEnv("REGION", "local"),
		LogLevel:        stringEnv("LOG_LEVEL", "info"),
		ReadTimeout:     readTimeout,
		WriteTimeout:    writeTimeout,
		IdleTimeout:     idleTimeout,
		ShutdownTimeout: shutdownTimeout,
		PingInterval:    pingInterval,
		MaxConnections:  maxConnections,
		MaxHeaderBytes:  maxHeaderBytes,
		RateLimitRPS:    rateLimitRPS,
		RateLimitBurst:  rateLimitBurst,
		EnableMetrics:   enableMetrics,
		EnableWS:        enableWS,
		Version:         stringEnv("APP_VERSION", "dev"),
		RequestSizeBytes: requestSizeBytes,
	}

	if strings.TrimSpace(cfg.Port) == "" {
		return Config{}, fmt.Errorf("PORT cannot be empty")
	}
	if cfg.MaxConnections < 1 {
		return Config{}, fmt.Errorf("MAX_CONNECTIONS must be at least 1")
	}
	if cfg.RateLimitRPS <= 0 {
		return Config{}, fmt.Errorf("RATE_LIMIT_RPS must be greater than 0")
	}
	if cfg.RateLimitBurst < 1 {
		return Config{}, fmt.Errorf("RATE_LIMIT_BURST must be at least 1")
	}

	return cfg, nil
}

func stringEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func durationEnv(key string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return duration, nil
}

func intEnv(key string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return parsed, nil
}

func int64Env(key string, fallback int64) (int64, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return parsed, nil
}

func floatEnv(key string, fallback float64) (float64, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return parsed, nil
}

func boolEnv(key string, fallback bool) (bool, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("invalid %s: %w", key, err)
	}
	return parsed, nil
}
