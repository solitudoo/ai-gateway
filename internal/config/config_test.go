package config

import (
	"testing"
	"time"
)

func validConfig() Config {
	return Config{
		Env: "local",
		HTTPServer: HTTPServer{
			Address:      "localhost:8080",
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 5 * time.Second,
			IdleTimeout:  5 * time.Second,
		},
		Postgres: Postgres{
			Host:           "127.0.0.1",
			Port:           5432,
			MaxConns:       10,
			ConnectTimeout: 5 * time.Second,
			User:           "test",
			Password:       "test",
			Database:       "test",
		},
	}
}

func TestValidateValidConfig(t *testing.T) {
	cfg := validConfig()
	err := cfg.validate()
	if err != nil {
		t.Fatal(err.Error())
	}
}

func TestValidateInvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*Config)
	}{
		{
			name: "empty env",
			modify: func(c *Config) {
				c.Env = ""
			},
		},
		{
			name: "empty address",
			modify: func(c *Config) {
				c.HTTPServer.Address = ""
			},
		},
		{
			name: "zero read timeout",
			modify: func(c *Config) {
				c.HTTPServer.ReadTimeout = 0
			},
		},
		{
			name: "negative read timeout",
			modify: func(c *Config) {
				c.HTTPServer.ReadTimeout = -5 * time.Second
			},
		},
		{
			name: "zero write timeout",
			modify: func(c *Config) {
				c.HTTPServer.WriteTimeout = 0
			},
		},
		{
			name: "zero idle timeout",
			modify: func(c *Config) {
				c.HTTPServer.IdleTimeout = 0
			},
		},
		{
			name: "empty host",
			modify: func(c *Config) {
				c.Postgres.Host = ""
			},
		},
		{
			name: "zero port",
			modify: func(c *Config) {
				c.Postgres.Port = 0
			},
		},
		{
			name: "zero max connections",
			modify: func(c *Config) {
				c.Postgres.MaxConns = 0
			},
		},
		{
			name: "negative max connections",
			modify: func(c *Config) {
				c.Postgres.MaxConns = -1
			},
		},
		{
			name: "zero connect timeout",
			modify: func(c *Config) {
				c.Postgres.ConnectTimeout = 0
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			tt.modify(&cfg)
			err := cfg.validate()
			if err == nil {
				t.Fatalf("expected validation error, got nil")
			}
		})
	}
}
