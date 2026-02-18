package app

import "github.com/byu-oit/golib/config/envault"

type Config struct {
	Env    string
	DBName string
}

func LoadConfig() Config {
	return Config{
		Env:    envault.GetEnvOrDefault("APP_ENV", "development"),
		DBName: envault.GetEnvOrDefault("DB_NAME", "PG"),
	}
}
