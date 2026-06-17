package config

import (
	"log"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	ServiceName string `env:"SERVICE_NAME" json:"service_name" required:"true" default:"account-service"`
	AppEnv      string `env:"APP_ENV" json:"app_env" required:"true" default:"development"`
	Host        string `env:"HTTP_HOST" json:"host" required:"true" default:"localhost"`
	Port        int    `env:"HTTP_PORT" json:"port" required:"true" default:"9000"`
	LogLevel    string `env:"LOG_LEVEL" json:"log_level" required:"true" default:"info"`
	DbDsn       string `env:"DB_DSN" json:"db_dsn" required:"true"`

	JwtSecret             string `env:"JWT_SECRET" json:"jsw_secret" required:"true"`
	AccessTokenTTLminutes int    `env:"ACCESS_TOKEN_TTL_MINUTES" json:"access_ttl_minutes" required:"true" default:"60"`
	RefreshTokenTTLDays   int    `env:"REFRESH_TOKEN_TTL_DYAS" json:"refresh_ttl_days" required:"true" default:"30"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	cfg := &Config{}

	if err := env.Parse(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
