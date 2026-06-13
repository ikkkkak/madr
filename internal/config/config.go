package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env          string
	HTTPPort     string
	DBDSN        string
	RedisURL     string
	JWTSecret    string
	JWTAccessTTL time.Duration
	JWTRefreshTTL time.Duration
	OTPExpiry    time.Duration
	FreeShippingThresholdCents int
	S3Bucket     string
	S3Region     string
	S3Endpoint   string
	S3AccessKey  string
	S3SecretKey  string
	CDNBaseURL   string
	CloudinaryCloudName string
	CloudinaryAPIKey    string
	CloudinaryAPISecret string
	CloudinaryFolder    string
	AppwriteEndpoint    string
	AppwriteProjectID   string
	AppwriteAPIKey      string
}

func Load() *Config {
	accessTTL := 15 * time.Minute
	if v := os.Getenv("JWT_ACCESS_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			accessTTL = d
		}
	}
	refreshTTL := 7 * 24 * time.Hour
	if v := os.Getenv("JWT_REFRESH_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			refreshTTL = d
		}
	}
	freeThreshold := 500000 // 5000 MRU in cents
	if v := os.Getenv("FREE_SHIPPING_THRESHOLD_CENTS"); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			freeThreshold = i
		}
	}
	// Cloud Run sets PORT automatically; prefer it over HTTP_PORT.
	httpPort := getEnv("HTTP_PORT", "8080")
	if p := os.Getenv("PORT"); p != "" {
		httpPort = p
	}

	return &Config{
		Env:                        getEnv("ENV", "development"),
		HTTPPort:                   httpPort,
		DBDSN:                      getEnv("DATABASE_URL", "postgres://maisonadrar:44441318!@localhost:5432/maisonadrardb?sslmode=disable"),
		RedisURL:                   getEnv("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:                  getEnv("JWT_SECRET", "change-me-in-production"),
		JWTAccessTTL:               accessTTL,
		JWTRefreshTTL:               refreshTTL,
		OTPExpiry:                  5 * time.Minute,
		FreeShippingThresholdCents:  freeThreshold,
		S3Bucket:                   getEnv("S3_BUCKET", ""),
		S3Region:                   getEnv("S3_REGION", "us-east-1"),
		S3Endpoint:                 getEnv("S3_ENDPOINT", ""),
		S3AccessKey:                getEnv("S3_ACCESS_KEY", ""),
		S3SecretKey:                getEnv("S3_SECRET_KEY", ""),
		CDNBaseURL:                 getEnv("CDN_BASE_URL", ""),
		CloudinaryCloudName:        getEnv("CLOUDINARY_CLOUD_NAME", "drutlzcnj"),
		CloudinaryAPIKey:           getEnv("CLOUDINARY_API_KEY", "869677522419439"),
		CloudinaryAPISecret:        getEnv("CLOUDINARY_API_SECRET", "I55R-6EgSR7NxAQ28ut0zifkilw"),
		CloudinaryFolder:           getEnv("CLOUDINARY_FOLDER", "maison-adrar"),
		AppwriteEndpoint:           firstNonEmpty(getEnv("APPWRITE_ENDPOINT", ""), "https://fra.cloud.appwrite.io/v1"),
		AppwriteProjectID:          resolveAppwriteProjectID(),
		AppwriteAPIKey:             getEnv("APPWRITE_API_KEY", ""),
	}
}

func resolveAppwriteProjectID() string {
	if v := getEnv("APPWRITE_PROJECT_ID", ""); v != "" {
		return v
	}
	if v := getEnv("EXPO_PUBLIC_APPWRITE_PROJECT_ID", ""); v != "" {
		return v
	}
	// Local dev fallback — matches my-app/.env when .env was not loaded.
	if getEnv("ENV", "development") == "development" {
		return "6a2c3ca5002b6b3464e4"
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return trimEnv(v)
		}
	}
	return ""
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return trimEnv(v)
	}
	return defaultVal
}

func trimEnv(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 {
		if (v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'') {
			return v[1 : len(v)-1]
		}
	}
	return v
}
