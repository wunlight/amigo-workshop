package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"time"
)

type Config struct {
	Env             string
	Port            string
	JwtSecret       string
	ShutdownTimeout time.Duration
	Database        DBConfig
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

func Load() Config {
	return Config{
		Env:             getEnv("APP_ENV", "development"),
		Port:            getEnv("PORT", "8080"),
		JwtSecret:       getEnv("JWT_SECRET", ""),
		ShutdownTimeout: 10 * time.Second,
		Database: DBConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
			Name:     getEnv("DB_NAME", "myapp"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
	}
}

func (c Config) IsProduction() bool { return c.Env == "production" }

func (c Config) Validate() error {
	if c.IsProduction() && c.Database.Password == "" {
		return errors.New("DB_PASSWORD is required in production")
	}
	return nil
}

func (d DBConfig) DSN() string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(d.User, d.Password),
		Host:   net.JoinHostPort(d.Host, d.Port),
		Path:   "/" + d.Name,
	}
	q := u.Query()
	q.Set("sslmode", d.SSLMode)
	u.RawQuery = q.Encode()

	return u.String()
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
