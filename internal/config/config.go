package config

import (
	"errors"
	"net"
	"os"
	"strings"

	"github.com/go-sql-driver/mysql"
)

type App struct {
	Port string
}

type CORS struct {
	AllowedOrigins []string
}
type Config struct {
	App  App
	DB   *mysql.Config
	CORS CORS
}

func env(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}

	return val
}

func loadDB() *mysql.Config {
	cfg := mysql.NewConfig()
	cfg.Addr = net.JoinHostPort(env("DB_HOST", "127.0.0.1"), env("DB_PORT", "3306"))
	cfg.Net = "tcp"
	cfg.User = env("DB_USER", "root")
	cfg.Passwd = env("DB_PASSWORD", "")
	cfg.DBName = env("DB_NAME", "article")
	cfg.ParseTime = true
	cfg.MultiStatements = true
	cfg.ClientFoundRows = true // update with unchanged data must not count as not found

	return cfg
}

func LoadEnv() (*Config, error) {
	cfg := &Config{
		App: App{
			Port: env("APP_PORT", "8000"),
		},
		DB: loadDB(),
		CORS: CORS{
			AllowedOrigins: strings.Split(env("CORS_ALLOWED_ORIGINS", "http://localhost:3000"), ","),
		},
	}

	if cfg.DB.Passwd == "" {
		return nil, errors.New("DB_PASSWORD kosong, load dulu file .env")
	}
	return cfg, nil
}
