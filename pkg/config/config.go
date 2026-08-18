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
	URL             string        `env:"PG_DATABASE_URL_INTERNAL"`
	MaxConns        int32         `env:"PG_MAX_CONNS" envDefault:"20"`
	MinConns        int32         `env:"PG_MIN_CONNS" envDefault:"2"`
	MaxConnLifetime time.Duration `env:"PG_MAX_CONN_LIFETIME" envDefault:"1h"`
	MaxConnIdleTime time.Duration `env:"PG_MAX_CONN_IDLE_TIME" envDefault:"15m"`
	QueryTimeout    time.Duration `env:"PG_QUERY_TIMEOUT" envDefault:"5s"`
}

type ServerConfig struct {
	Port         string        `env:"SERVER_PORT_INTERNAL" envDefault:"8080"`
	HostUrl      string        `env:"SERVER_HOST_URL" envDefault:"localhost"`
	ReadTimeout  time.Duration `env:"SERVER_READ_TIMEOUT" envDefault:"5s"`
	WriteTimeout time.Duration `env:"SERVER_WRITE_TIMEOUT" envDefault:"10s"`
	IdleTimeout  time.Duration `env:"SERVER_IDLE_TIMEOUT" envDefault:"60s"`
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
