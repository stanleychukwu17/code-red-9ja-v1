// Package config provides configuration management for the API application.
// It handles loading environment variables from .env files and system environment,
// with support for default values and type conversion.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"sync"
	"time"

	"free9ja/api/internal/utils"

	"github.com/joho/godotenv"
)

// DatabaseConfig holds database connection parameters.
// These settings control the connection pool behavior and database connection details.
type DatabaseConfig struct {
	URL       string // Database connection URL (e.g., postgres://user:pass@host:port/db)
	MaxConns  int    // Maximum number of open connections to the database
	IdleConns int    // Maximum number of idle connections in the pool
	// ConnTimeout time.Duration // Connection timeout (currently commented out)
	// MaxLifetime time.Duration // Maximum lifetime of a connection (currently commented out)
}

// RedisConfig holds Redis connection parameters.
type RedisConfig struct {
	Addr     string // Redis server address (e.g., localhost:6379)
	Password string // Redis password (empty if no authentication)
	DB       int    // Redis database number (default 0)
}

// R2Config holds Cloudflare R2 object-storage credentials and bucket settings.
// These are used to initialize the S3-compatible R2 client for presigned uploads.
type R2Config struct {
	AccountID        string // Cloudflare Account ID (required)
	AccessKeyID      string // R2 API token access key (required)
	SecretAccessKey  string // R2 API token secret (required)
	BucketName       string // Target bucket name (required)
	AssetsBucketName string // Dedicated media assets bucket name (e.g. assets)
	AssetsPublicURL  string // Dedicated public CDN domain for media assets (e.g. https://assets-cdn.free9ja.com)
	// PublicURL is the custom domain or r2.dev URL used to build public object URLs.
	// e.g. "https://files.free9ja.com" or "https://pub-xxx.r2.dev"
	PublicURL string
	ZoneID    string // Cloudflare Zone ID for Edge Cache purging
	APIToken  string // Cloudflare API Token for Edge Cache purging
}

// Config holds the complete application configuration.
// It includes environment settings, server port, and database configuration.
type Config struct {
	Env                  string         // Application environment (development, staging, production)
	Port                 string         // Server port for HTTP listener
	Database             DatabaseConfig // Database connection configuration
	Redis                RedisConfig    // Redis connection configuration
	R2                   R2Config       // Cloudflare R2 storage configuration
	GeminiAPIKey         string
	GeminiModel          string
	GeminiFallbackModel  string
	GeminiImageModel     string
	JWTSecret            string
	JWTAccessExpiration  time.Duration
	JWTRefreshExpiration time.Duration
	WorkerConcurrency    int    // Concurrency for Asynq background workers (default 10)
	INECAPIBaseURL       string // Upstream INEC IReV API base URL
	INECUploadToR2       bool   // Default: upload scraped INEC sheets to R2
	INECAIExtract        bool   // Default: run Gemini OCR on scraped INEC sheets
	INECSaveToLocal      bool   // Default (dev only): save scraped INEC sheets to local folder
	INECCronEnabled      bool   // Enable 15-minute INEC IReV background sync cron
	MockEEc8aTargetParty string // Dev-only target party short name for Mock E-EC8A simulations
}

var (
	cfg  *Config   // Global configuration instance (singleton)
	once sync.Once // Ensures Load() is only executed once (thread-safe)
)

// Load loads the application configuration using the singleton pattern.
// It loads environment variables from .env files and system environment,
// applies default values, and performs validation. This function is thread-safe
// and will only initialize the configuration once, regardless of how many times it's called.
func Load() *Config {
	once.Do(func() {
		var err error

		cfg, err = LoadConfig()

		if err != nil {
			slog.Error("Failed to load configuration", "error", err)
			os.Exit(1)
		}
	})

	return cfg
}

func LoadConfig() (*Config, error) {
	// get the paths to the .env
	envPath, envLocalPath := GetEnvPath()

	// check if we're running in a CI/CD environment
	isCiCd := GetEnv("IS_CI_CD", "false")

	// if we're running in a CI/CD environment, skip loading .env files
	if isCiCd == "true" {
		slog.Info("Running in CI/CD environment, skipping .env file loading")
	} else {
		// Load files only if they exist. We load envLocalPath first so that
		// its values take precedence (godotenv.Load does not overwrite existing values).
		var loaded bool
		if _, err := os.Stat(envLocalPath); err == nil {
			if err := godotenv.Load(envLocalPath); err == nil {
				loaded = true
			} else {
				slog.Warn("Error loading .env.local file", "error", err)
			}
		}
		if _, err := os.Stat(envPath); err == nil {
			if err := godotenv.Load(envPath); err == nil {
				loaded = true
			} else {
				slog.Warn("Error loading .env file", "error", err)
			}
		}
		if !loaded {
			slog.Warn("No .env or .env.local files were loaded, relying on system environment variables")
		}
	}

	db_host := GetEnv("DB_HOST", "localhost")
	db_user := GetEnv("DB_USER", "")
	db_pass := GetEnv("DB_PASSWORD", "")
	db_name := GetEnv("DB_NAME", "")
	db_port := GetEnv("DB_PORT", "")
	db_sslmode := GetEnv("DB_SSLMODE", "disable")
	redis_addr := GetEnv("REDIS_ADDR", "") //localhost:6379
	redis_port := GetEnv("REDIS_PORT", "")
	redis_password := GetEnv("REDIS_PASSWORD", "")
	redis_db := GetIntEnv("REDIS_DB", 0)
	is_testing := GetEnv("IS_TESTING", "false")

	if db_name == "" || db_user == "" || db_pass == "" || db_port == "" || redis_addr == "" || redis_port == "" {
		return nil, fmt.Errorf("DB_NAME, DB_USER, DB_PASSWORD, DB_PORT, REDIS_ADDR, and REDIS_PORT must be set")
	}

	// if testing, setup test containers for postgres and redis
	if is_testing == "true" {
		// setup postgres test container
		testDbConfig, _, err := utils.SetupPostgresTestContainer(db_user, db_pass, db_name, db_port)
		if err != nil {
			return nil, fmt.Errorf("failed to setup postgres test container: %w", err)
		}
		db_port = testDbConfig.Port

		// setup redis test container
		redis_addr, _, err = utils.SetupRedisTestContainer(redis_port)
		if err != nil {
			return nil, fmt.Errorf("failed to setup redis test container: %w", err)
		}
	}

	// create db connection url
	db_url := utils.FormatPostgresDSN(db_user, db_pass, db_host, db_port, db_name, db_sslmode)

	// jwt secret and expirations
	jwtSecret := GetEnv("JWT_SECRET", "free9ja_jwt_secret_key_for_dev_only")
	jwtAccessExpStr := GetEnv("JWT_ACCESS_EXPIRATION", "15m")
	jwtRefreshExpStr := GetEnv("JWT_REFRESH_EXPIRATION", "720h") // 30 days in hours

	jwtAccessExp, err := time.ParseDuration(jwtAccessExpStr)
	if err != nil {
		jwtAccessExp = 15 * time.Minute
	}

	jwtRefreshExp, err := time.ParseDuration(jwtRefreshExpStr)
	if err != nil {
		jwtRefreshExp = 30 * 24 * time.Hour
	}

	configInstance := &Config{
		// Environment tier: "development", "staging", or "production"
		Env: GetEnv("ENV", "development"),

		// HTTP server listener port (e.g., 4100)
		Port: GetEnv("PORT", "4100"),

		// Primary PostgreSQL connection pool settings
		Database: DatabaseConfig{
			URL: db_url, // Full connection string (e.g., postgres://user:pass@host:5432/dbname?sslmode=disable)
		},

		// Redis / AWS ElastiCache connection for Asynq job queue, distributed locks, and caching
		Redis: RedisConfig{
			Addr:     redis_addr,     // Host:port (e.g., localhost:6379 or elastiCache-endpoint:6379)
			Password: redis_password, // Auth token or password (leave empty if none configured)
			DB:       redis_db,       // Redis logical database index (defaults to 0)
		},

		// Cloudflare R2 (S3-compatible) object storage for result sheet uploads, agent photos, and edge cache
		R2: R2Config{
			AccountID:        GetEnv("R2_ACCOUNT_ID", ""),        // Cloudflare account identifier
			AccessKeyID:      GetEnv("R2_ACCESS_KEY_ID", ""),     // S3-compatible access key ID
			SecretAccessKey:  GetEnv("R2_SECRET_ACCESS_KEY", ""), // S3-compatible secret access key
			BucketName:       GetEnv("R2_BUCKET_NAME", ""),       // Target R2 bucket name
			AssetsBucketName: GetEnv("R2_BUCKET_ASSETS_NAME", ""),
			AssetsPublicURL:  GetEnv("R2_ASSETS_PUBLIC_URL", "https://assets-cdn.free9ja.com"),
			PublicURL:        GetEnv("R2_PUBLIC_URL", ""),        // CDN / Public domain URL (e.g., https://files.free9ja.com)
			ZoneID:           GetEnv("CLOUDFLARE_ZONE_ID", ""),   // Zone ID for Cloudflare cache purging
			APIToken:         GetEnv("CLOUDFLARE_API_TOKEN", ""), // API token with cache purge permissions
		},

		// Google Gemini API key used by the INEC result grabber for OCR & result sheet parsing
		GeminiAPIKey:        GetEnv("GEMINI_API_KEY", ""),
		GeminiModel:         GetEnv("GEMINI_MODEL", "gemini-3.8-flash"),
		GeminiFallbackModel: GetEnv("GEMINI_FALLBACK_MODEL", "gemini-4-hydrogen"),
		GeminiImageModel:    GetEnv("GEMINI_IMAGE_MODEL", "gemini-nano-banana-3"),

		// Authentication tokens & lifetime settings
		JWTSecret:            jwtSecret,     // Secret key used to sign and verify HMAC-SHA256 JWT tokens
		JWTAccessExpiration:  jwtAccessExp,  // Short-lived access token duration (default: 15m)
		JWTRefreshExpiration: jwtRefreshExp, // Long-lived refresh token duration (default: 720h / 30 days)

		// Concurrency limit for Asynq background workers processing queue jobs on this instance
		WorkerConcurrency: GetIntEnv("WORKER_CONCURRENCY", 10),

		// INEC Result Grabber defaults (can be overridden per-environment via .env)
		INECAPIBaseURL:  GetEnv("INEC_API_BASE_URL", "https://dolphin-app-sleqh.ondigitalocean.app/api/v1"),
		INECUploadToR2:  GetBoolEnv("INEC_UPLOAD_TO_R2", true),
		INECAIExtract:   GetBoolEnv("INEC_AI_EXTRACT", true),
		INECSaveToLocal: GetBoolEnv("INEC_SAVE_TO_LOCAL", false),
		INECCronEnabled:      GetBoolEnv("INEC_CRON_ENABLED", true),
		MockEEc8aTargetParty: GetEnv("MOCK_EEC8A_TARGET_PARTY", ""),
	}

	// Validation: Ensure critical variables are set
	if configInstance.Database.URL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}
	if configInstance.Redis.Addr == "" {
		return nil, fmt.Errorf("REDIS_ADDR is not set")
	}
	if configInstance.GeminiAPIKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY is not set")
	}
	if configInstance.R2.AssetsBucketName == "" {
		return nil, fmt.Errorf("R2_BUCKET_ASSETS_NAME is not set")
	}

	return configInstance, nil
}

// getEnv retrieves an environment variable value with a fallback default.
// It first checks the system environment, then returns the default value if not found.
func GetEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetIntEnv retrieves an environment variable as an integer with a fallback default.
// It attempts to parse the environment variable as an integer, returning the default
// value if the variable is not set or cannot be parsed as an integer.
func GetIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return defaultValue
}

// GetBoolEnv retrieves an environment variable as a boolean with a fallback default.
func GetBoolEnv(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if b, err := strconv.ParseBool(value); err == nil {
			return b
		}
	}
	return defaultValue
}

func GetEnvPath() (envPath string, envLocalPath string) {
	// Try local relative path first
	envPath = ".env"
	envLocalPath = ".env.local"

	// If relative path doesn't exist, check apps/api/ relative to root, else fallback to hardcoded Windows path
	if _, err := os.Stat(envPath); os.IsNotExist(err) {
		if _, err := os.Stat("apps/api/.env"); err == nil {
			envPath = "apps/api/.env"
			envLocalPath = "apps/api/.env.local"
		} else {
			envPath = "D:/Sz-projects/50-main-projects/3-free9ja/apps/api/.env"
			envLocalPath = "D:/Sz-projects/50-main-projects/3-free9ja/apps/api/.env.local"
		}
	}

	// if the user sets a .env custom path, then return the custom path
	if GetEnv("ENV_PATH", "") != "" {
		envPath = GetEnv("ENV_PATH", "")
	}

	// if the user sets a .env.local custom path, then return the custom path
	if GetEnv("ENV_LOCAL_PATH", "") != "" {
		envLocalPath = GetEnv("ENV_LOCAL_PATH", "")
	}

	return
}
