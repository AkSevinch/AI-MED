package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config — вся конфигурация, читаемая из переменных окружения
type Config struct {
	Port          string
	DatabaseURL   string
	SessionSecret string
	UploadDir     string

	AIProvider string
	GigaChat   GigaChatConfig

	CORSOrigins []string
}

// GigaChatConfig описывает подключение к GigaChat
type GigaChatConfig struct {
	AuthKey string
	Scope   string
	Model   string
	BaseURL string
	AuthURL string
	Timeout time.Duration
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// Load читает конфигурацию из окружения с dev-значениями по умолчанию
func Load() (*Config, error) {
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		dsn = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=disable",
			env("DB_USER", "postgres"),
			env("DB_PASSWORD", "password"),
			env("DB_HOST", "localhost"),
			env("DB_PORT", "5432"),
			env("DB_NAME", "medical_db"),
		)
	}

	// переопределение ssl-режима БД через DB_SSLMODE
	if ssl := strings.TrimSpace(os.Getenv("DB_SSLMODE")); ssl != "" && !strings.Contains(dsn, "sslmode=") {
		sep := "?"
		if strings.Contains(dsn, "?") {
			sep = "&"
		}
		dsn += sep + "sslmode=" + ssl
	}

	cfg := &Config{
		Port:          env("PORT", "5001"),
		DatabaseURL:   dsn,
		SessionSecret: env("SECRET_KEY", "dev-secret-key-change-me"),
		UploadDir:     env("UPLOAD_DIR", "uploads"),
		AIProvider:    strings.ToLower(env("AI_PROVIDER", "gigachat")),
		GigaChat: GigaChatConfig{
			AuthKey: env("GIGACHAT_AUTH_KEY", ""),
			Scope:   env("GIGACHAT_SCOPE", "GIGACHAT_API_PERS"),
			Model:   env("GIGACHAT_MODEL", "GigaChat-2-Max"),
			BaseURL: env("GIGACHAT_BASE_URL", "https://api.giga.chat/v1"),
			AuthURL: env("GIGACHAT_AUTH_URL", "https://ngw.devices.sberbank.ru:9443/api/v2/oauth"),
			Timeout: time.Duration(AtoiDefault("GIGACHAT_TIMEOUT_SECONDS", 180)) * time.Second,
		},
		CORSOrigins: splitOrigins(env("CORS_ORIGINS",
			"http://localhost:3000,http://127.0.0.1:3000")),
	}
	return cfg, nil
}

func splitOrigins(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// AtoiDefault — хелпер для необязательных целочисленных переменных окружения
func AtoiDefault(key string, def int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
