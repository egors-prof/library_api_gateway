package config
import (
	"os"
)

type Config struct {
	Port              string
	AuthServiceURL    string
	ProductServiceURL string
}

func Load() *Config {
	return &Config{
		Port:              getEnv("PORT", ":7777"),
		AuthServiceURL:    getEnv("LIBRARY_AUTH_SERVICE_URL", "http://localhost:8888"),
		ProductServiceURL: getEnv("LIBRARY_BOOKS_SERVICE_URL", "http://localhost:9999"),
	}
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}