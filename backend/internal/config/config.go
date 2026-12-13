package config

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	AppName   string `mapstructure:"APP_NAME"`
	AppEnv    string `mapstructure:"APP_ENV"`
	AppPort   string `mapstructure:"APP_PORT"`
	ClientURL string `mapstructure:"CLIENT_URL"`

	// Database (Primary — Write Master)
	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     string `mapstructure:"DB_PORT"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`
	DBSSLMode  string `mapstructure:"DB_SSLMODE"`

	// Database (Read Replica)
	DBReadHost string `mapstructure:"DB_READ_HOST"`
	DBReadPort string `mapstructure:"DB_READ_PORT"`

	// Redis
	RedisHost     string `mapstructure:"REDIS_HOST"`
	RedisPassword string `mapstructure:"REDIS_PASSWORD"`
	RedisDB       int    `mapstructure:"REDIS_DB"`

	// JWT
	JWTAccessSecret  string `mapstructure:"JWT_ACCESS_SECRET"`
	JWTRefreshSecret string `mapstructure:"JWT_REFRESH_SECRET"`
	JWTAccessExpiry  string `mapstructure:"JWT_ACCESS_EXPIRY"`
	JWTRefreshExpiry string `mapstructure:"JWT_REFRESH_EXPIRY"`

	// Kafka
	KafkaBrokers       string `mapstructure:"KAFKA_BROKERS"`
	KafkaConsumerGroup string `mapstructure:"KAFKA_CONSUMER_GROUP"`

	// NATS
	NatsURL string `mapstructure:"NATS_URL"`

	// Meilisearch
	MeilisearchURL    string `mapstructure:"MEILISEARCH_URL"`
	MeilisearchAPIKey string `mapstructure:"MEILISEARCH_API_KEY"`

	// SMS Gateway
	SMSProvider string `mapstructure:"SMS_PROVIDER"` // "log" or "http"
	SMSAPIURL   string `mapstructure:"SMS_API_URL"`
	SMSAPIKey   string `mapstructure:"SMS_API_KEY"`
	SMSSenderID string `mapstructure:"SMS_SENDER_ID"`

	// MinIO / S3
	MinioEndpoint  string `mapstructure:"MINIO_ENDPOINT"`
	MinioAccessKey string `mapstructure:"MINIO_ACCESS_KEY"`
	MinioSecretKey string `mapstructure:"MINIO_SECRET_KEY"`
	MinioBucket    string `mapstructure:"MINIO_BUCKET"`
	MinioUseSSL    bool   `mapstructure:"MINIO_USE_SSL"`
	StorageURL     string `mapstructure:"STORAGE_PUBLIC_URL"`

	// FCM Push Notifications
	FCMServerKey string `mapstructure:"FCM_SERVER_KEY"` // deprecated: legacy FCM API, unused by the v1 sender below

	// Firebase Cloud Messaging (FCM HTTP v1 API)
	FirebaseProjectID          string `mapstructure:"FIREBASE_PROJECT_ID"`
	FirebaseServiceAccountJSON string `mapstructure:"FIREBASE_SERVICE_ACCOUNT_JSON"` // raw JSON string, or a path to the downloaded .json file

	// SSLCommerz Payment Gateway
	SSLStoreID    string `mapstructure:"SSL_STORE_ID"`
	SSLStorePass  string `mapstructure:"SSL_STORE_PASS"`
	SSLSandbox    bool   `mapstructure:"SSL_SANDBOX"`
	SSLBaseURL    string `mapstructure:"SSL_BASE_URL"`
	SSLSuccessURL string `mapstructure:"SSL_SUCCESS_URL"`
	SSLFailURL    string `mapstructure:"SSL_FAIL_URL"`
	SSLCancelURL  string `mapstructure:"SSL_CANCEL_URL"`
	SSLIPNURL     string `mapstructure:"SSL_IPN_URL"`

	// bKash Payment Gateway (Tokenized Checkout)
	BKashAppKey      string `mapstructure:"BKASH_APP_KEY"`
	BKashAppSecret   string `mapstructure:"BKASH_APP_SECRET"`
	BKashUsername    string `mapstructure:"BKASH_USERNAME"`
	BKashPassword    string `mapstructure:"BKASH_PASSWORD"`
	BKashBaseURL     string `mapstructure:"BKASH_BASE_URL"`
	BKashCallbackURL string `mapstructure:"BKASH_CALLBACK_URL"`

	// Payment confirmation security
	PaymentWebhookSecret      string `mapstructure:"PAYMENT_WEBHOOK_SECRET"`
	StripeSecretKey           string `mapstructure:"STRIPE_SECRET_KEY"`
	StripeWebhookSecret       string `mapstructure:"STRIPE_WEBHOOK_SECRET"`
	StripePublishableKey      string `mapstructure:"STRIPE_PUBLISHABLE_KEY"`
	PayPalClientID            string `mapstructure:"PAYPAL_CLIENT_ID"`
	PayPalClientSecret        string `mapstructure:"PAYPAL_CLIENT_SECRET"`
	PayPalSandbox             bool   `mapstructure:"PAYPAL_SANDBOX"`
	SettingsEncKey            string `mapstructure:"SETTINGS_ENC_KEY"`
	WalletTopupDevAutoConfirm bool   `mapstructure:"WALLET_TOPUP_DEV_AUTOCONFIRM"`

	// AI Configuration (Gemini 2.0 Flash / LLM Engine)
	AIProvider         string  `mapstructure:"AI_PROVIDER"`
	GeminiAPIKey       string  `mapstructure:"GEMINI_API_KEY"`
	AIMaxTokens        int     `mapstructure:"AI_MAX_TOKENS"`
	AITemperature      float64 `mapstructure:"AI_TEMPERATURE"`
	AICacheTTL         int     `mapstructure:"AI_CACHE_TTL"`
	AIRateLimitPerUser int     `mapstructure:"AI_RATE_LIMIT_PER_USER"`

	// Anthropic Claude API (smart-notification tone personalization)
	AnthropicAPIKey string `mapstructure:"ANTHROPIC_API_KEY"`
	AnthropicModel  string `mapstructure:"ANTHROPIC_MODEL"`

	// Google OAuth / Sign-In Client ID
	GoogleClientID string `mapstructure:"GOOGLE_CLIENT_ID"`

	// SMTP Email Configuration
	SMTPEnabled    bool   `mapstructure:"SMTP_ENABLED"`
	SMTPHost       string `mapstructure:"SMTP_HOST"`
	SMTPPort       int    `mapstructure:"SMTP_PORT"`
	SMTPUsername   string `mapstructure:"SMTP_USERNAME"`
	SMTPPassword   string `mapstructure:"SMTP_PASSWORD"`
	SMTPFromEmail  string `mapstructure:"SMTP_FROM_EMAIL"`
	SMTPFromName   string `mapstructure:"SMTP_FROM_NAME"`
	SMTPEncryption string `mapstructure:"SMTP_ENCRYPTION"` // "starttls", "ssl", "none"

	// 3-Tier Sourcing & Concierge Engine (Private Internal Network)
	SearXNGURL       string `mapstructure:"SEARXNG_URL"`
	Crawl4AIURL      string `mapstructure:"CRAWL4AI_URL"`
	Crawl4AIAPIToken string `mapstructure:"CRAWL4AI_API_TOKEN"`
}

func LoadConfig() (*Config, error) {
	viper.AutomaticEnv()

	envFiles := []string{".env", "backend/.env", "../.env"}
	var loaded bool
	for _, file := range envFiles {
		viper.SetConfigFile(file)
		if err := viper.ReadInConfig(); err == nil {
			log.Printf("Loaded configuration from: %s", file)
			loaded = true
			break
		}
	}

	if !loaded {
		log.Printf("Warning: .env file not found, using system environment variables")
	}

	for _, key := range []string{
		"APP_NAME", "APP_ENV", "APP_PORT", "CLIENT_URL",
		"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE",
		"DB_READ_HOST", "DB_READ_PORT",
		"REDIS_HOST", "REDIS_PASSWORD", "REDIS_DB",
		"JWT_ACCESS_SECRET", "JWT_REFRESH_SECRET", "JWT_ACCESS_EXPIRY", "JWT_REFRESH_EXPIRY",
		"KAFKA_BROKERS", "KAFKA_CONSUMER_GROUP",
		"NATS_URL",
		"MEILISEARCH_URL", "MEILISEARCH_API_KEY",
		"SMS_PROVIDER", "SMS_API_URL", "SMS_API_KEY", "SMS_SENDER_ID",
		"MINIO_ENDPOINT", "MINIO_ACCESS_KEY", "MINIO_SECRET_KEY", "MINIO_BUCKET", "MINIO_USE_SSL",
		"STORAGE_PUBLIC_URL",
		"FCM_SERVER_KEY",
		"FIREBASE_PROJECT_ID", "FIREBASE_SERVICE_ACCOUNT_JSON",
		"SSL_STORE_ID", "SSL_STORE_PASS", "SSL_SANDBOX", "SSL_BASE_URL", "SSL_SUCCESS_URL", "SSL_FAIL_URL", "SSL_CANCEL_URL", "SSL_IPN_URL",
		"BKASH_APP_KEY", "BKASH_APP_SECRET", "BKASH_USERNAME", "BKASH_PASSWORD", "BKASH_BASE_URL", "BKASH_CALLBACK_URL",
		"STRIPE_SECRET_KEY", "STRIPE_WEBHOOK_SECRET", "STRIPE_PUBLISHABLE_KEY",
		"PAYPAL_CLIENT_ID", "PAYPAL_CLIENT_SECRET", "PAYPAL_SANDBOX",
		"PAYMENT_WEBHOOK_SECRET", "WALLET_TOPUP_DEV_AUTOCONFIRM", "SETTINGS_ENC_KEY",
		"AI_PROVIDER", "GEMINI_API_KEY", "AI_MAX_TOKENS", "AI_TEMPERATURE", "AI_CACHE_TTL", "AI_RATE_LIMIT_PER_USER",
		"ANTHROPIC_API_KEY", "ANTHROPIC_MODEL",
		"GOOGLE_CLIENT_ID",
		"SMTP_ENABLED", "SMTP_HOST", "SMTP_PORT", "SMTP_USERNAME", "SMTP_PASSWORD",
		"SMTP_FROM_EMAIL", "SMTP_FROM_NAME", "SMTP_ENCRYPTION",
		"SEARXNG_URL", "CRAWL4AI_URL", "CRAWL4AI_API_TOKEN",
	} {
		viper.BindEnv(key)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	if cfg.AppPort == "" {
		cfg.AppPort = "8080"
	}
	if cfg.AppEnv == "" {
		cfg.AppEnv = "development"
	}
	if cfg.DBPort == "" {
		cfg.DBPort = "5432"
	}
	if cfg.DBHost == "" {
		cfg.DBHost = "localhost"
	}
	if cfg.RedisHost == "" {
		cfg.RedisHost = "localhost:6379"
	}
	if cfg.KafkaBrokers == "" {
		cfg.KafkaBrokers = "localhost:9092"
	}
	if cfg.KafkaConsumerGroup == "" {
		cfg.KafkaConsumerGroup = "kazi-workers"
	}
	if cfg.NatsURL == "" {
		cfg.NatsURL = "nats://localhost:4222"
	}
	if cfg.MeilisearchURL == "" {
		cfg.MeilisearchURL = "http://localhost:7700"
	}
	if cfg.SMSProvider == "" {
		cfg.SMSProvider = "log"
	}
	if cfg.MinioEndpoint == "" {
		cfg.MinioEndpoint = "localhost:9000"
	}
	if cfg.MinioBucket == "" {
		cfg.MinioBucket = "kazi-media"
	}
	if cfg.DBReadHost == "" {
		cfg.DBReadHost = cfg.DBHost
	}
	if cfg.DBReadPort == "" {
		cfg.DBReadPort = cfg.DBPort
	}
	if cfg.AIProvider == "" {
		cfg.AIProvider = "gemini"
	}
	if cfg.AIMaxTokens <= 0 {
		cfg.AIMaxTokens = 2048
	}
	if cfg.AITemperature <= 0 {
		cfg.AITemperature = 0.7
	}
	if cfg.AICacheTTL <= 0 {
		cfg.AICacheTTL = 3600
	}
	if cfg.AIRateLimitPerUser <= 0 {
		cfg.AIRateLimitPerUser = 20
	}
	if cfg.SMTPPort <= 0 {
		cfg.SMTPPort = 587
	}
	if cfg.SMTPFromName == "" {
		cfg.SMTPFromName = "KAZI SuperApp"
	}
	if cfg.SMTPEncryption == "" {
		cfg.SMTPEncryption = "starttls"
	}
	if cfg.SMTPHost != "" && cfg.SMTPUsername != "" && cfg.SMTPPassword != "" {
		cfg.SMTPEnabled = true
	}

	isProd := strings.EqualFold(cfg.AppEnv, "production")

	// Default to official bKash Tokenized Checkout Sandbox credentials only in non-production
	if !isProd {
		if cfg.BKashBaseURL == "" {
			cfg.BKashBaseURL = "https://tokenized.sandbox.bka.sh/v1.2.0-beta"
		}
		if cfg.BKashAppKey == "" {
			cfg.BKashAppKey = "4f6o0cjiki2rfm34kfdadl1eqq"
		}
		if cfg.BKashAppSecret == "" {
			cfg.BKashAppSecret = "2is7hdktrekvrbljjh44ll3d9l1dtjo4pasmjvs5vl5qr3fug4b"
		}
		if cfg.BKashUsername == "" {
			cfg.BKashUsername = "sandboxTokenizedUser02"
		}
		if cfg.BKashPassword == "" {
			cfg.BKashPassword = "sandboxTokenizedUser02@12345"
		}
	}
	if cfg.BKashCallbackURL == "" {
		cfg.BKashCallbackURL = cfg.ClientURL + "/api/v1/payments/bkash/callback"
	}

	// Default to official SSLCommerz Sandbox credentials only in non-production
	if !isProd {
		if cfg.SSLStoreID == "" {
			cfg.SSLStoreID = "testbox"
		}
		if cfg.SSLStorePass == "" {
			cfg.SSLStorePass = "qwerty"
		}
		if !viper.IsSet("SSL_SANDBOX") {
			cfg.SSLSandbox = true
		}
	}
	if cfg.SSLBaseURL == "" {
		if cfg.SSLSandbox {
			cfg.SSLBaseURL = "https://sandbox.sslcommerz.com"
		} else {
			cfg.SSLBaseURL = "https://securepay.sslcommerz.com"
		}
	}
	if cfg.SSLSuccessURL == "" {
		cfg.SSLSuccessURL = cfg.ClientURL + "/api/v1/payments/ssl/callback"
	}
	if cfg.SSLFailURL == "" {
		cfg.SSLFailURL = cfg.ClientURL + "/api/v1/payments/ssl/callback"
	}
	if cfg.SSLCancelURL == "" {
		cfg.SSLCancelURL = cfg.ClientURL + "/api/v1/payments/ssl/callback"
	}
	if cfg.SSLIPNURL == "" {
		cfg.SSLIPNURL = cfg.ClientURL + "/api/v1/payments/ssl/ipn"
	}

	return &cfg, nil
}
