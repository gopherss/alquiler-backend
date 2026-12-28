package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv             string
	Port               string
	DatabaseURL        string
	JWTSecret          string
	JWTExpiration      time.Duration
	RefreshTTL         time.Duration
	MigrationsPath     string
	UploadDir          string
	AllowedOrigins     []string
	SupabaseStorage    string
	SupabaseURL        string
	SupabaseServiceKey string
	SupabaseBucket     string

	AdminEmail            string
	AdminPassword         string
	AdminFirstName        string
	AdminPaternalLastName string
	AdminMaternalLastName string
	AdminDNI              string
	AdminBirthDate        string
	AdminPhone            string
	AdminAddress          string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		AppEnv:                getEnv("APP_ENV", "development"),
		Port:                  getEnv("PORT", "1323"),
		DatabaseURL:           getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/alquilerperu?sslmode=disable"),
		JWTSecret:             getEnv("JWT_SECRET", "dev-only-change-this-secret"),
		MigrationsPath:        getEnv("MIGRATIONS_PATH", "file://migrations"),
		UploadDir:             getEnv("UPLOAD_DIR", "./uploads"),
		SupabaseStorage:       getEnv("SUPABASE_STORAGE", "local"),
		SupabaseURL:           getEnv("SUPABASE_URL", ""),
		SupabaseServiceKey:    getEnv("SUPABASE_SECRET_KEY", getEnv("SUPABASE_SERVICE_ROLE_KEY", "")),
		SupabaseBucket:        getEnv("SUPABASE_BUCKET", "listings"),
		AllowedOrigins:        splitList(getEnv("ALLOWED_ORIGINS", "http://localhost:1323,http://localhost:19006,http://localhost:8081,http://localhost:3000")),
		AdminEmail:            strings.ToLower(getEnv("ADMIN_EMAIL", "")),
		AdminPassword:         os.Getenv("ADMIN_PASSWORD"),
		AdminFirstName:        getEnv("ADMIN_FIRST_NAME", "Admin"),
		AdminPaternalLastName: getEnv("ADMIN_PATERNAL_LAST_NAME", "Root"),
		AdminMaternalLastName: getEnv("ADMIN_MATERNAL_LAST_NAME", "Sistema"),
		AdminDNI:              getEnv("ADMIN_DNI", "00000000"),
		AdminBirthDate:        getEnv("ADMIN_BIRTH_DATE", "1990-01-01"),
		AdminPhone:            getEnv("ADMIN_PHONE", "999999999"),
		AdminAddress:          getEnv("ADMIN_ADDRESS", "Dirección no especificada"),
	}

	ttlMinutes, err := strconv.Atoi(getEnv("JWT_TTL_MINUTES", "15"))
	if err != nil || ttlMinutes <= 0 {
		return Config{}, fmt.Errorf("JWT_TTL_MINUTES debe ser un número positivo")
	}
	cfg.JWTExpiration = time.Duration(ttlMinutes) * time.Minute

	refreshDays, err := strconv.Atoi(getEnv("REFRESH_TTL_DAYS", "30"))
	if err != nil || refreshDays <= 0 {
		return Config{}, fmt.Errorf("REFRESH_TTL_DAYS debe ser un número positivo")
	}
	cfg.RefreshTTL = time.Duration(refreshDays) * 24 * time.Hour

	if cfg.AppEnv == "production" && (cfg.JWTSecret == "" || cfg.JWTSecret == "dev-only-change-this-secret") {
		return Config{}, fmt.Errorf("JWT_SECRET es obligatorio en producción")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func splitList(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}
