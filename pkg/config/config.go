package config

import (
	"os"
	"strconv"
)

type Config struct {
	Version   string
	Port      string
	LogLevel  string
	RateLimit int
}

func Load() Config {
	c := Config{
		Version:   "0.1.0",
		Port:       ":8080",
		LogLevel:  "info",
		RateLimit: 100,
	}

	if v := os.Getenv("PORT"); v != "" {
		c.Port = ":" + v
	}
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		c.LogLevel = v
	}
	if v := os.Getenv("RATE_LIMIT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.RateLimit = n
		}
	}

	return c
}
