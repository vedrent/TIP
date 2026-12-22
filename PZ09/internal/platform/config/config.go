package config

import (
	"os"
	"strconv"
)

type Config struct {
	DB_DSN     string
	BcryptCost int
	Addr       string
}

func Load() Config {
	cost := 12
	if v := os.Getenv("BCRYPT_COST"); v != "" {
		if n, e := strconv.Atoi(v); e == nil && n >= 10 && n <= 16 {
			cost = n
		}
	}
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	return Config{
		DB_DSN:     os.Getenv("DB_DSN"),
		BcryptCost: cost,
		Addr:       addr,
	}
}
