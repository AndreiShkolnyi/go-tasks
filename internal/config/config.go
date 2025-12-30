package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig
	Postgres PostgresConfig
	Redis    RedisConfig
}

type RedisConfig struct {
	Addr     string
	Password string
}

type AppConfig struct {
	Env       string
	Port      int
	JWTSecret string
}

type PostgresConfig struct {
	DSN             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

func Load() (*Config, error) {
	v := viper.New()

	v.AutomaticEnv()

	v.SetDefault("APP_ENV", "local")
	v.SetDefault("APP_PORT", 8080)

	cfg := &Config{
		App: AppConfig{
			Env:       v.GetString("APP_ENV"),
			Port:      v.GetInt("APP_PORT"),
			JWTSecret: v.GetString("JWT_SECRET"),
		},
		Postgres: PostgresConfig{
			DSN:             v.GetString("DATABASE_URL"),
			MaxConns:        v.GetInt32("MAX_CONNS"),
			MinConns:        v.GetInt32("MIN_CONNS"),
			MaxConnLifetime: v.GetDuration("MAX_CONN_LIFETIME"),
			MaxConnIdleTime: v.GetDuration("MAX_CONN_IDLE_TIME"),
		},
		Redis: RedisConfig{
			Addr:     v.GetString("REDIS_ADDR"),
			Password: v.GetString("REDIS_PASSWORD"),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if c.Postgres.DSN == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.App.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}
	return nil
}
