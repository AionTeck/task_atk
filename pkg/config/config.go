package config

import (
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Application ApplicationConfig
	Server      ServerConfig
	Database    DatabaseConfig
	Swagger     SwaggerConfig
	Auth        AuthConfig
}

type ApplicationConfig struct {
	LogLevel string `env:"LOG_LEVEL" envDefault:"info"`
}

type AuthConfig struct {
	JwtAuthSecret string        `env:"JWT_AUTH_SECRET"`
	TokenTTL      time.Duration `env:"JWT_TOKEN_TTL" envDefault:"24h"`
}

type DatabaseConfig struct {
	URL string `env:"PG_DATABASE_URL_INTERNAL"`
}

type ServerConfig struct {
	Port    string `env:"SERVER_PORT_INTERNAL" envDefault:"8080"`
	HostUrl string `env:"SERVER_HOST_URL" envDefault:"localhost"`
}

type SwaggerConfig struct {
	Host string `env:"SWAGGER_HOST"`
}

func Load() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}

	if cfg.Swagger.Host == "" {
		cfg.Swagger.Host = cfg.Server.HostUrl + ":" + cfg.Server.Port
	}

	return cfg, nil
}
