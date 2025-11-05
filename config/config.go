package config

import "time"

type Config struct {
	Addr         string
	ReadDeadline time.Duration
}

func NewConfig() *Config {
	return &Config{
		Addr:         "localhost:8080",
		ReadDeadline: 10,
	}
}
