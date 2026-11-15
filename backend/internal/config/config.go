package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	AppName   string `mapstructure:"APP_NAME"`
	AppEnv    string `mapstructure:"APP_ENV"`
	AppPort   string `mapstructure:"APP_PORT"`
	ClientURL string `mapstructure:"CLIENT_URL"`

	// Database
	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     string `mapstructure:"DB_PORT"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`
	DBSSLMode  string `mapstructure:"DB_SSLMODE"`

	// Redis
	RedisHost     string `mapstructure:"REDIS_HOST"`
	RedisPassword string `mapstructure:"REDIS_PASSWORD"`
	RedisDB       int    `mapstructure:"REDIS_DB"`

	// JWT
	JWTAccessSecret  string `mapstructure:"JWT_ACCESS_SECRET"`
	JWTRefreshSecret string `mapstructure:"JWT_REFRESH_SECRET"`
	JWTAccessExpiry  string `mapstructure:"JWT_ACCESS_EXPIRY"`
	JWTRefreshExpiry string `mapstructure:"JWT_REFRESH_EXPIRY"`
}

func LoadConfig() (*Config, error) {
	viper.AutomaticEnv()

	// Look for .env in current folder, backend folder, or parent folder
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

	// Bind env vars so Unmarshal picks them up even without a config file
	for _, key := range []string{
		"APP_NAME", "APP_ENV", "APP_PORT", "CLIENT_URL",
		"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE",
		"REDIS_HOST", "REDIS_PASSWORD", "REDIS_DB",
		"JWT_ACCESS_SECRET", "JWT_REFRESH_SECRET", "JWT_ACCESS_EXPIRY", "JWT_REFRESH_EXPIRY",
	} {
		viper.BindEnv(key)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// Defaults if empty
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

	return &cfg, nil
}
