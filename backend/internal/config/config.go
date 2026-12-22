package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr          string
	DatabaseURL       string
	MigrationsPath    string
	CORSOrigins       []string
	CookieSecure      bool
	CookieDomain      string
	SessionTTL        time.Duration
	BootstrapEmail    string
	BootstrapPassword string
	LogLevel          string
	StoragePath       string
	R2Endpoint        string
	R2Bucket          string
	R2AccessKeyID     string
	R2SecretAccessKey string
	R2Region          string
	StorageQuotaBytes int64
	ClamdAddr         string
	TrustedProxies    []string
	APIRateLimit      int
	APIRateWindow     time.Duration
	PublicURL         string
	NjiwaMailURL      string
	NjiwaMailAPIKey   string
	NjiwaMailFrom     string
	SetupToken        string
	ClamAVEnabled     bool
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:          getenv("HTTP_ADDR", ":8080"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		MigrationsPath:    getenv("MIGRATIONS_PATH", "migrations"),
		CookieSecure:      getenvBool("COOKIE_SECURE", false),
		CookieDomain:      os.Getenv("COOKIE_DOMAIN"),
		SessionTTL:        getenvDuration("SESSION_TTL", 14*24*time.Hour),
		BootstrapEmail:    strings.TrimSpace(strings.ToLower(os.Getenv("BOOTSTRAP_EMAIL"))),
		BootstrapPassword: os.Getenv("BOOTSTRAP_PASSWORD"),
		LogLevel:          getenv("LOG_LEVEL", "info"),
		StoragePath:       getenv("STORAGE_PATH", "data/files"),
		R2Endpoint:        strings.TrimRight(getenv("R2_ENDPOINT", ""), "/"),
		R2Bucket:          getenv("R2_BUCKET", ""),
		R2AccessKeyID:     getenv("R2_ACCESS_KEY_ID", ""),
		R2SecretAccessKey: getenv("R2_SECRET_ACCESS_KEY", ""),
		R2Region:          getenv("R2_REGION", "auto"),
		StorageQuotaBytes: getenvInt64("STORAGE_QUOTA_BYTES", 5<<30),
		ClamdAddr:         getenv("CLAMD_ADDR", ""),
		APIRateLimit:      int(getenvInt64("API_RATE_LIMIT", 600)),
		APIRateWindow:     getenvDuration("API_RATE_WINDOW", time.Minute),
		PublicURL:         strings.TrimRight(getenv("PUBLIC_URL", ""), "/"),
		NjiwaMailURL:      strings.TrimRight(getenv("NJIWA_MAIL_URL", ""), "/"),
		NjiwaMailAPIKey:   getenv("NJIWA_MAIL_API_KEY", ""),
		NjiwaMailFrom:     getenv("NJIWA_MAIL_FROM", ""),
		SetupToken:        getenv("SETUP_TOKEN", ""),
		ClamAVEnabled:     getenvBool("CLAMAV_ENABLED", false),
	}
	for _, cidr := range strings.Split(getenv("TRUSTED_PROXIES", ""), ",") {
		cidr = strings.TrimSpace(cidr)
		if cidr != "" {
			cfg.TrustedProxies = append(cfg.TrustedProxies, cidr)
		}
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.R2AccessKeyID == "" && cfg.R2SecretAccessKey == "" {
		cfg.R2Endpoint = ""
		cfg.R2Bucket = ""
	} else if cfg.R2Endpoint == "" || cfg.R2Bucket == "" || cfg.R2AccessKeyID == "" || cfg.R2SecretAccessKey == "" {
		return Config{}, fmt.Errorf("R2_ENDPOINT, R2_BUCKET, R2_ACCESS_KEY_ID, and R2_SECRET_ACCESS_KEY are all required for object storage")
	}
	if cfg.ClamAVEnabled && cfg.ClamdAddr == "" {
		return Config{}, fmt.Errorf("CLAMD_ADDR is required when CLAMAV_ENABLED is true")
	}

	origins := getenv("CORS_ORIGINS", "http://localhost:5173")
	for _, origin := range strings.Split(origins, ",") {
		origin = strings.TrimSpace(origin)
		if origin != "" {
			cfg.CORSOrigins = append(cfg.CORSOrigins, origin)
		}
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func getenvBool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getenvInt64(key string, fallback int64) int64 {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
