package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.yaml.in/yaml/v3"
)

type Config struct {
	Env        string     `yaml:"env"`
	HTTPServer HTTPServer `yaml:"http_server"`
	Postgres   Postgres   `yaml:"postgres"`
}

type HTTPServer struct {
	Address      string        `yaml:"address"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	IdleTimeout  time.Duration `yaml:"idle_timeout"`
}

type Postgres struct {
	Host           string        `yaml:"host"`
	Port           uint16        `yaml:"port"`
	MaxConns       int32         `yaml:"max_conns"`
	ConnectTimeout time.Duration `yaml:"connect_timeout"`
	User           string        `yaml:"-"`
	Password       string        `yaml:"-"`
	Database       string        `yaml:"-"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal config file: %w", err)
	}
	err = godotenv.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load .env: %w", err)
	}
	user, exists := os.LookupEnv("POSTGRES_USER")
	if !exists || user == "" {
		return nil, fmt.Errorf("POSTGRES_USER is required")
	}
	cfg.Postgres.User = user
	password, exists := os.LookupEnv("POSTGRES_PASSWORD")
	if !exists || password == "" {
		return nil, fmt.Errorf("POSTGRES_PASSWORD is required")
	}
	cfg.Postgres.Password = password
	dbName, exists := os.LookupEnv("POSTGRES_DB")
	if !exists || dbName == "" {
		return nil, fmt.Errorf("POSTGRES_DB is required")
	}
	cfg.Postgres.Database = dbName
	return &cfg, nil
}
