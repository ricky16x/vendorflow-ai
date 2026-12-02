package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds all server-side configuration loaded from environment variables.
type Config struct {
	Port                   string
	AppEnv                 string
	AllowedOrigins         []string
	DatabaseURL            string
	SupabaseURL            string
	SupabaseServiceRoleKey string
	SupabaseStorageBucket  string
	LocalStorageDir        string
	GroqAPIKey             string
	GroqModel              string
	MaxUploadBytes         int64
}

// Load reads .env (if present) and environment variables into Config.
func Load() *Config {
	// Load from root or backend .env if present (ignore error in production)
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	port := getEnv("PORT", "8080")
	appEnv := getEnv("APP_ENV", "development")

	originsRaw := getEnv("ALLOWED_ORIGINS", "http://localhost:3000")
	var origins []string
	for _, o := range strings.Split(originsRaw, ",") {
		trimmed := strings.TrimRight(strings.TrimSpace(o), "/")
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	maxUploadMB := 10
	if v := os.Getenv("MAX_UPLOAD_MB"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			maxUploadMB = parsed
		}
	}

	return &Config{
		Port:                   port,
		AppEnv:                 appEnv,
		AllowedOrigins:         origins,
		DatabaseURL:            strings.TrimSpace(os.Getenv("DATABASE_URL")),
		SupabaseURL:            strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/"),
		SupabaseServiceRoleKey: strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY")),
		SupabaseStorageBucket:  getEnv("SUPABASE_STORAGE_BUCKET", "vendor-documents"),
		LocalStorageDir:        getEnv("LOCAL_STORAGE_DIR", "./storage"),
		GroqAPIKey:             strings.TrimSpace(os.Getenv("GROQ_API_KEY")),
		GroqModel:              strings.TrimSpace(os.Getenv("GROQ_MODEL")),
		MaxUploadBytes:         int64(maxUploadMB) * 1024 * 1024,
	}
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}
