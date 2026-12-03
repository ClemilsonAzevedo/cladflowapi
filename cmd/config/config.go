package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	App   AppConfig   `mapstructure:",squash"`
	DB    DBConfig    `mapstructure:",squash"`
	Redis RedisConfig `mapstructure:",squash"`
	JWT   JWTConfig   `mapstructure:",squash"`
	Asynq AsynqConfig `mapstructure:",squash"`
	SMTP  SMTPConfig  `mapstructure:",squash"`
	Auth  AuthConfig  `mapstructure:",squash"`
}

type SMTPConfig struct {
	Host      string `mapstructure:"SMTP_HOST"`
	Port      int    `mapstructure:"SMTP_PORT"`
	User      string `mapstructure:"SMTP_USER"`
	Password  string `mapstructure:"SMTP_PASSWORD"`
	FromEmail string `mapstructure:"SMTP_FROM_EMAIL"`
	FromName  string `mapstructure:"SMTP_FROM_NAME"`
	UseTLS    bool   `mapstructure:"SMTP_USE_TLS"`
}

type AuthConfig struct {
	// LoginMaxAttempts: tentativas falhadas antes de bloquear (por email+IP).
	// 0 (default) usa 5.
	LoginMaxAttempts int `mapstructure:"AUTH_LOGIN_MAX_ATTEMPTS"`
	// LoginBlockMinutes: janela de bloqueio em minutos. 0 (default) usa 15.
	LoginBlockMinutes int `mapstructure:"AUTH_LOGIN_BLOCK_MINUTES"`
	// AllowedOrigins: lista CSV de origens aceites no /auth/refresh (CSRF).
	// Vazio = sem verificação (útil para mobile-only deployments).
	AllowedOrigins string `mapstructure:"AUTH_ALLOWED_ORIGINS"`
}

// LoginMaxAttemptsOrDefault devolve o limite efectivo (5 se não definido).
func (a AuthConfig) LoginMaxAttemptsOrDefault() int {
	if a.LoginMaxAttempts <= 0 {
		return 5
	}
	return a.LoginMaxAttempts
}

// LoginBlockMinutesOrDefault devolve a janela em minutos (15 se não definida).
func (a AuthConfig) LoginBlockMinutesOrDefault() int {
	if a.LoginBlockMinutes <= 0 {
		return 15
	}
	return a.LoginBlockMinutes
}

type AppConfig struct {
	Name      string `mapstructure:"APP_NAME" validate:"required"`
	Env       string `mapstructure:"APP_ENV" validate:"required"`
	Host      string `mapstructure:"HTTP_HOST" validate:"required"`
	Port      int    `mapstructure:"HTTP_PORT" validate:"required,min=1"`
	Version   string `mapstructure:"APP_VERSION" validate:"required"`
	UploadDir string `mapstructure:"APP_UPLOAD_DIR"`
}

type DBConfig struct {
	Host     string `mapstructure:"DB_HOST" validate:"required"`
	Port     int    `mapstructure:"DB_PORT" validate:"required,min=1"`
	User     string `mapstructure:"DB_USER" validate:"required"`
	Password string `mapstructure:"DB_PASSWORD"`
	Name     string `mapstructure:"DB_NAME" validate:"required"`
	SSLMode  string `mapstructure:"DB_SSLMODE" validate:"required"`
}

type RedisConfig struct {
	Host     string `mapstructure:"REDIS_HOST" validate:"required"`
	Port     int    `mapstructure:"REDIS_PORT" validate:"required,min=1"`
	Password string `mapstructure:"REDIS_PASSWORD"`
	DB       int    `mapstructure:"REDIS_DB"`
}

type JWTConfig struct {
	Secret     string `mapstructure:"JWT_SECRET" validate:"required,min=16"`
	Expiration string `mapstructure:"JWT_EXPIRATION" validate:"required"`
}

type AsynqConfig struct {
	QueueName   string `mapstructure:"ASYNQ_QUEUE_NAME" validate:"required"`
	Concurrency int    `mapstructure:"ASYNQ_CONCURRENCY" validate:"required,min=1"`
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return Config{}, errors.Join(errors.New("load .env"), err)
		}
	}

	v := viper.New()
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	bindEnvKeys(v)

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, errors.Join(errors.New("load config"), err)
	}

	if err := validator.New().Struct(cfg); err != nil {
		return Config{}, errors.Join(errors.New("validate config"), err)
	}

	return cfg, nil
}

func bindEnvKeys(v *viper.Viper) {
	keys := []string{
		"APP_NAME", "APP_ENV", "APP_VERSION", "APP_UPLOAD_DIR", "HTTP_HOST", "HTTP_PORT",
		"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE",
		"REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD", "REDIS_DB",
		"JWT_SECRET", "JWT_EXPIRATION",
		"ASYNQ_QUEUE_NAME", "ASYNQ_CONCURRENCY",
		"SMTP_HOST", "SMTP_PORT", "SMTP_USER", "SMTP_PASSWORD",
		"SMTP_FROM_EMAIL", "SMTP_FROM_NAME", "SMTP_USE_TLS",
		"AUTH_LOGIN_MAX_ATTEMPTS", "AUTH_LOGIN_BLOCK_MINUTES", "AUTH_ALLOWED_ORIGINS",
	}
	for _, key := range keys {
		_ = v.BindEnv(key)
	}
}

func (c Config) Address() string {
	return fmt.Sprintf("%s:%d", c.App.Host, c.App.Port)
}

func (c Config) PostgresDSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.DB.Host,
		c.DB.Port,
		c.DB.User,
		c.DB.Password,
		c.DB.Name,
		c.DB.SSLMode,
	)
}

func (c Config) RedisAddress() string {
	return fmt.Sprintf("%s:%d", c.Redis.Host, c.Redis.Port)
}
