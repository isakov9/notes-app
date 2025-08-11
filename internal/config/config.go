package config

import (
	"errors"
	"github.com/caarlos0/env/v11"
	"time"
)

type Config struct {
	HttpListenAddress string        `env:"HTTP_LISTEN_ADDR" envDefault:":8080"`
	LogLevel          string        `env:"LOG_LEVEL" envDefault:"INFO"`
	PostgresDatabase  string        `env:"POSTGRES_DATABASE"`
	PostgresEndpoint  string        `env:"POSTGRES_ENDPOINT"`
	PostgresPort      int           `env:"POSTGRES_PORT"`
	PostgresUsername  string        `env:"POSTGRES_USERNAME"`
	PostgresPassword  string        `env:"POSTGRES_PASSWORD"`
	SigningKey        string        `env:"SIGNING_KEY"`
	JwtTTLDuration    time.Duration `env:"JWT_TTL_DURATION"`
}

func GetConfig() (*Config, error) {
	cfg := &Config{}

	if err := env.Parse(cfg); err != nil {
		return nil, errors.New("failed to parse config")
	}

	return cfg, nil
}
