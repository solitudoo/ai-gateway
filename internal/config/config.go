package config

import "time"

type Config struct {
	Env        string     `yaml:"env"`
	HTTPServer HTTPServer `json:"http_server"`
	Postgres   Postgres   `json:"postgres"`
}

type HTTPServer struct {
	Address      string        `yaml:"address"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	IdleTimeout  time.Duration `yaml:"idle_timeout"`
}

type Postgres struct {
	Host           string        `json:"host"`
	Port           uint16        `json:"port"`
	MaxConns       int32         `json:"max_conns"`
	ConnectTimeout time.Duration `json:"connect_timeout"`
	User           string        `yaml:"-"`
	Password       string        `yaml:"-"`
	Database       string        `yaml:"-"`
}
