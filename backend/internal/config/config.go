package config

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	examplePlaceholderKEK        = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
	examplePlaceholderBlindIndex = "ZmVkY2JhOTg3NjU0MzIxMGZlZGNiYTk4NzY1NDMyMTA="
)

// LoadOptions controls which configuration sections are required during LoadWithOptions.
type LoadOptions struct {
	RequireCrypto bool
}

// KeyDiagnostics exposes non-secret metadata about loaded encryption keys for startup logs.
type KeyDiagnostics struct {
	EnvSource    string
	ActiveKEKVer int16
	KEKVersions  []int
	ActiveKEKFP  string
	BlindIndexFP string
}

// LoadDotEnv loads ./.env only when APP_ENV is not "production".
// It returns "dotenv" when a .env file was loaded, or "process" otherwise.
func LoadDotEnv() string {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") {
		return "process"
	}
	if err := godotenv.Load(); err == nil {
		return "dotenv"
	}
	return "process"
}

func shortFingerprint(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:4])
}

// DBPoolConfig holds database/sql pool tuning, loaded from env.
type DBPoolConfig struct {
	MaxOpenConns           int
	MaxIdleConns           int
	ConnMaxLifetimeSeconds int
}

type Config struct {
	AppEnv                     string
	AppPort                    string
	DatabaseURL                string
	KEKs                       map[int16][]byte
	ActiveKEKVer               int16
	BlindIndexKey              []byte
	CORSAllowOrigin            string
	StorageDriver              string
	StorageLocalRoot           string
	AssetUploadKeyTTLSeconds   int
	AssetLinkTTLSeconds        int
	AssetAccessWindowSeconds   int
	AssetStreamTimeoutSec      int
	AssetMaxSizeBytes          int64
	S3Endpoint                 string
	S3Region                   string
	S3Bucket                   string
	S3AccessKey                string
	S3SecretKey                string
	S3ForcePathStyle           bool
	MinIOEndpoint              string
	MinIOAccessKey             string
	MinIOSecretKey             string
	MinIOBucket                string
	MinIOUseSSL                bool
	GDriveAccessToken          string
	GDriveFolderID             string
	OneDriveAccessToken        string
	OneDriveFolderPath         string
	BelibayarBaseURL           string
	BelibayarAPIKey            string
	BelibayarSecretKey         string
	BelibayarWebhookSecret     string
	BelibayarTimeoutSeconds    int
	BiteshipBaseURL            string
	BiteshipAPIKey             string
	BiteshipTimeoutSeconds     int
	BiteshipWebhookHeaderKey   string
	BiteshipWebhookHeaderValue string
	BiteshipMaxActiveCouriers  int
	KalogBaseURL               string
	KalogTimeoutSeconds        int
	KalogDefaultOrigin         string
	KalogDefaultProduct        string

	DBMaxOpenConns           int
	DBMaxIdleConns           int
	DBConnMaxLifetimeSeconds int

	LogLevel       string
	LogFile        string
	LogSlowQueryMs int

	GoogleClientID          string
	GoogleClientSecret      string
	GoogleRedirectURL       string
	GoogleAllowedDomains    []string
	IAMAccessTokenTTL       time.Duration
	IAMRefreshTokenTTL      time.Duration
	IAMRefreshCookieName    string
	IAMRefreshCookieSecure  bool
	IAMBootstrapOwnerEmails []string
	IAMFrontendURL          string
	IAMDevLoginEnabled      bool
	IAMDevDefaultRoleSlugs  []string
	IAMAllowedOrigins       []string

	OTelEnabled         bool
	OTelServiceName     string
	OTelEndpoint        string
	OTelHeaders         map[string]string
	OTelTracesExporter  string
	OTelMetricsExporter string
	OTelSamplerRatio    float64
}

func Load() (Config, error) {
	return LoadWithOptions(LoadOptions{RequireCrypto: true})
}

func LoadWithOptions(opts LoadOptions) (Config, error) {
	appEnv := strings.ToLower(getEnv("APP_ENV", "development"))
	appPort := getEnv("APP_PORT", "8080")
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	var (
		activeVer   int16
		keks        map[int16][]byte
		blindSecret []byte
	)

	if opts.RequireCrypto {
		activeVerStr := getEnv("APP_ACTIVE_KEK_VERSION", "1")
		activeVer64, err := strconv.ParseInt(activeVerStr, 10, 16)
		if err != nil || activeVer64 <= 0 {
			return Config{}, fmt.Errorf("invalid APP_ACTIVE_KEK_VERSION: %q", activeVerStr)
		}
		activeVer = int16(activeVer64)

		keks = make(map[int16][]byte)
		for _, env := range os.Environ() {
			parts := strings.SplitN(env, "=", 2)
			if len(parts) != 2 {
				continue
			}
			if strings.HasPrefix(parts[0], "APP_KEK_V") {
				verStr := strings.TrimPrefix(parts[0], "APP_KEK_V")
				v, err := strconv.ParseInt(verStr, 10, 16)
				if err != nil || v <= 0 {
					continue
				}
				trimmed := strings.TrimSpace(parts[1])
				if appEnv == "production" && trimmed == examplePlaceholderKEK {
					return Config{}, fmt.Errorf("%s cannot use example placeholder value in production", parts[0])
				}
				keyBytes, err := base64.StdEncoding.DecodeString(trimmed)
				if err != nil || len(keyBytes) != 32 {
					return Config{}, fmt.Errorf("%s must be base64-encoded 32-byte key", parts[0])
				}
				keks[int16(v)] = keyBytes
			}
		}

		if _, ok := keks[activeVer]; !ok {
			return Config{}, fmt.Errorf("active KEK version %d (APP_KEK_V%d) not found", activeVer, activeVer)
		}

		blindSecretB64 := strings.TrimSpace(os.Getenv("APP_BLIND_INDEX_SECRET"))
		if appEnv == "production" && blindSecretB64 == examplePlaceholderBlindIndex {
			return Config{}, fmt.Errorf("APP_BLIND_INDEX_SECRET cannot use example placeholder value in production")
		}
		blindSecret, err = base64.StdEncoding.DecodeString(blindSecretB64)
		if err != nil || len(blindSecret) < 32 {
			return Config{}, fmt.Errorf("APP_BLIND_INDEX_SECRET must be base64-encoded >=32-byte key")
		}
	}

	iamAccessTTL := getEnvDuration("IAM_ACCESS_TOKEN_TTL", 15*time.Minute)
	iamRefreshTTL := getEnvDuration("IAM_REFRESH_TOKEN_TTL", 24*time.Hour)
	if iamAccessTTL <= 0 || iamRefreshTTL <= 0 {
		return Config{}, fmt.Errorf("IAM_ACCESS_TOKEN_TTL and IAM_REFRESH_TOKEN_TTL must be positive durations")
	}

	belibayarBaseURL := strings.TrimRight(getEnv("BELIBAYAR_BASE_URL", "https://api.belibayar.id"), "/")

	return Config{
		AppEnv:          appEnv,
		AppPort:         appPort,
		DatabaseURL:     dbURL,
		KEKs:            keks,
		ActiveKEKVer:    activeVer,
		BlindIndexKey:   blindSecret,
		CORSAllowOrigin: getEnv("CORS_ALLOW_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000"),

		StorageDriver:              strings.ToLower(getEnv("STORAGE_DRIVER", "local")),
		StorageLocalRoot:           getEnv("STORAGE_LOCAL_ROOT", "./storage_data"),
		AssetUploadKeyTTLSeconds:   getEnvInt("ASSET_UPLOAD_KEY_TTL_SECONDS", 300),
		AssetLinkTTLSeconds:        getEnvInt("ASSET_LINK_TTL_SECONDS", 300),
		AssetAccessWindowSeconds:   getEnvInt("ASSET_ACCESS_WINDOW_SECONDS", 60),
		AssetStreamTimeoutSec:      getEnvInt("ASSET_STREAM_TIMEOUT_SECONDS", 60),
		AssetMaxSizeBytes:          int64(getEnvInt("ASSET_MAX_SIZE_BYTES", 10*1024*1024)),
		S3Endpoint:                 getEnv("S3_ENDPOINT", "https://s3.amazonaws.com"),
		S3Region:                   getEnv("S3_REGION", "ap-southeast-1"),
		S3Bucket:                   getEnv("S3_BUCKET", ""),
		S3AccessKey:                getEnv("S3_ACCESS_KEY", ""),
		S3SecretKey:                getEnv("S3_SECRET_KEY", ""),
		S3ForcePathStyle:           getEnv("S3_FORCE_PATH_STYLE", "false") == "true",
		MinIOEndpoint:              getEnv("MINIO_ENDPOINT", "http://127.0.0.1:9000"),
		MinIOAccessKey:             getEnv("MINIO_ACCESS_KEY", ""),
		MinIOSecretKey:             getEnv("MINIO_SECRET_KEY", ""),
		MinIOBucket:                getEnv("MINIO_BUCKET", "sewerp-assets"),
		MinIOUseSSL:                getEnv("MINIO_USE_SSL", "false") == "true",
		GDriveAccessToken:          getEnv("GDRIVE_ACCESS_TOKEN", ""),
		GDriveFolderID:             getEnv("GDRIVE_FOLDER_ID", ""),
		OneDriveAccessToken:        getEnv("ONEDRIVE_ACCESS_TOKEN", ""),
		OneDriveFolderPath:         getEnv("ONEDRIVE_FOLDER_PATH", "sewerp-assets"),
		BelibayarBaseURL:           belibayarBaseURL,
		BelibayarAPIKey:            getEnv("BELIBAYAR_API_KEY", ""),
		BelibayarSecretKey:         getEnv("BELIBAYAR_SECRET_KEY", ""),
		BelibayarWebhookSecret:     getEnv("BELIBAYAR_WEBHOOK_SECRET", ""),
		BelibayarTimeoutSeconds:    getEnvInt("BELIBAYAR_TIMEOUT_SECONDS", 15),
		BiteshipBaseURL:            getEnv("BITESHIP_BASE_URL", "https://api.biteship.com"),
		BiteshipAPIKey:             strings.TrimSpace(os.Getenv("BITESHIP_API_KEY")),
		BiteshipTimeoutSeconds:     getEnvInt("BITESHIP_TIMEOUT_SECONDS", 20),
		BiteshipWebhookHeaderKey:   getEnv("BITESHIP_WEBHOOK_HEADER_KEY", "X-SewERP-Webhook"),
		BiteshipWebhookHeaderValue: os.Getenv("BITESHIP_WEBHOOK_HEADER_VALUE"),
		BiteshipMaxActiveCouriers:  getEnvInt("BITESHIP_MAX_ACTIVE_COURIERS", 3),
		KalogBaseURL:               getEnv("KALOG_BASE_URL", "https://kailogistik.id"),
		KalogTimeoutSeconds:        getEnvInt("KALOG_TIMEOUT_SECONDS", 20),
		KalogDefaultOrigin:         getEnv("KALOG_DEFAULT_ORIGIN", "1101486"),
		KalogDefaultProduct:        getEnv("KALOG_DEFAULT_PRODUCT", "1000025"),

		DBMaxOpenConns:           getEnvInt("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns:           getEnvInt("DB_MAX_IDLE_CONNS", 10),
		DBConnMaxLifetimeSeconds: getEnvInt("DB_CONN_MAX_LIFETIME_SECONDS", 300),

		LogLevel:       getEnv("LOG_LEVEL", "info"),
		LogFile:        getEnv("LOG_FILE", ""),
		LogSlowQueryMs: getEnvInt("LOG_SLOW_QUERY_MS", 500),

		GoogleClientID:          getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:      getEnv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL:       getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/api/v1/iam/auth/google/callback"),
		GoogleAllowedDomains:    splitCSV(getEnv("GOOGLE_ALLOWED_DOMAINS", "")),
		IAMAccessTokenTTL:       iamAccessTTL,
		IAMRefreshTokenTTL:      iamRefreshTTL,
		IAMRefreshCookieName:    getEnv("IAM_REFRESH_COOKIE_NAME", "sewerp_rt"),
		IAMRefreshCookieSecure:  getEnvBool("IAM_REFRESH_COOKIE_SECURE", false),
		IAMBootstrapOwnerEmails: splitCSVLower(getEnv("IAM_BOOTSTRAP_OWNER_EMAILS", "")),
		IAMFrontendURL:          strings.TrimRight(getEnv("IAM_FRONTEND_URL", "http://localhost:3000"), "/"),
		IAMDevLoginEnabled:      getEnvBool("IAM_DEV_LOGIN_ENABLED", false),
		IAMDevDefaultRoleSlugs:  splitCSVLower(getEnv("IAM_DEV_DEFAULT_ROLE_SLUGS", "")),
		IAMAllowedOrigins:       splitCSV(getEnv("IAM_ALLOWED_ORIGINS", getEnv("CORS_ALLOW_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000"))),

		OTelEnabled:         strings.EqualFold(getEnv("OTEL_ENABLED", "false"), "true"),
		OTelServiceName:     getEnv("OTEL_SERVICE_NAME", "sewerp-api"),
		OTelEndpoint:        getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4317"),
		OTelHeaders:         parseOTLPHeaders(getEnv("OTEL_EXPORTER_OTLP_HEADERS", "")),
		OTelTracesExporter:  strings.ToLower(getEnv("OTEL_TRACES_EXPORTER", "otlp")),
		OTelMetricsExporter: strings.ToLower(getEnv("OTEL_METRICS_EXPORTER", "otlp")),
		OTelSamplerRatio:    getEnvFloat("OTEL_TRACES_SAMPLER_RATIO", 1.0),
	}, nil
}

// DBPool returns the database pool tuning as a single value.
func (c Config) DBPool() DBPoolConfig {
	return DBPoolConfig{
		MaxOpenConns:           c.DBMaxOpenConns,
		MaxIdleConns:           c.DBMaxIdleConns,
		ConnMaxLifetimeSeconds: c.DBConnMaxLifetimeSeconds,
	}
}

// KeyDiagnostics returns non-secret metadata suitable for startup logs.
func (c Config) KeyDiagnostics(envSource string) KeyDiagnostics {
	versions := make([]int, 0, len(c.KEKs))
	for v := range c.KEKs {
		versions = append(versions, int(v))
	}
	sort.Ints(versions)
	return KeyDiagnostics{
		EnvSource:    envSource,
		ActiveKEKVer: c.ActiveKEKVer,
		KEKVersions:  versions,
		ActiveKEKFP:  shortFingerprint(c.KEKs[c.ActiveKEKVer]),
		BlindIndexFP: shortFingerprint(c.BlindIndexKey),
	}
}

func getEnvInt(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func splitCSVLower(raw string) []string {
	parts := splitCSV(raw)
	for i := range parts {
		parts[i] = strings.ToLower(parts[i])
	}
	return parts
}

func getEnvFloat(key string, fallback float64) float64 {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 {
			return f
		}
	}
	return fallback
}

// parseOTLPHeaders parses the W3C-style "key=value,key2=value2" header list
// used by OTEL_EXPORTER_OTLP_HEADERS. Malformed pairs are skipped.
func parseOTLPHeaders(raw string) map[string]string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	headers := make(map[string]string)
	for _, pair := range strings.Split(raw, ",") {
		kv := strings.SplitN(strings.TrimSpace(pair), "=", 2)
		if len(kv) != 2 || strings.TrimSpace(kv[0]) == "" {
			continue
		}
		headers[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
	}
	if len(headers) == 0 {
		return nil
	}
	return headers
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
