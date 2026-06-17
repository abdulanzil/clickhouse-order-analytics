package config

import "os"

// Config holds runtime configuration loaded from the environment.
type Config struct {
	ClickHouseAddr string
	Database       string
	Username       string
	Password       string
	APIPort        string
}

// Load reads configuration from environment variables, applying defaults.
func Load() Config {
	return Config{
		ClickHouseAddr: getEnv("CLICKHOUSE_ADDR", "localhost:9000"),
		Database:       getEnv("CLICKHOUSE_DATABASE", "analytics"),
		Username:       getEnv("CLICKHOUSE_USER", "default"),
		Password:       getEnv("CLICKHOUSE_PASSWORD", ""),
		APIPort:        getEnv("API_PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
