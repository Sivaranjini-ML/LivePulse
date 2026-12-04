package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	Port               string
	GinMode            string
	MongoURI           string
	MongoDBName        string
	RedisAddr          string
	RedisPassword      string
	RedisDB            int
	JWTSecret          string
	JWTExpiryHours     int
	CORSAllowedOrigins []string
}

// Load reads environment variables (optionally from .env) and returns a validated Config.
func Load() *Config {
	// Load .env if present; ignore missing file so OS environment variables work in production.
	if err := godotenv.Load(); err != nil {
		log.Println("config: no .env file found, reading from environment variables")
	}

	ginMode := getEnv("GIN_MODE", "debug")
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		if ginMode == "release" {
			log.Fatal("config: JWT_SECRET environment variable is required in release mode")
		}
		log.Println("config: WARNING - JWT_SECRET is not set; using insecure development default")
		jwtSecret = "livepulse-dev-secret-change-in-production"
	}

	redisDB := getEnvInt("REDIS_DB", 0)
	jwtExpiryHours := getEnvInt("JWT_EXPIRY_HOURS", 72)

	originsRaw := getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")
	var origins []string
	for _, o := range strings.Split(originsRaw, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	return &Config{
		Port:               getEnv("PORT", "8080"),
		GinMode:            ginMode,
		MongoURI:           getEnv("MONGODB_URI", "mongodb://localhost:27017"),
		MongoDBName:        getEnv("MONGODB_DB", "livepulse"),
		RedisAddr:          getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:      os.Getenv("REDIS_PASSWORD"),
		RedisDB:            redisDB,
		JWTSecret:          jwtSecret,
		JWTExpiryHours:     jwtExpiryHours,
		CORSAllowedOrigins: origins,
	}
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	val, err := strconv.Atoi(raw)
	if err != nil {
		log.Printf("config: invalid integer for %s=%q, using default %d", key, raw, fallback)
		return fallback
	}
	return val
}
