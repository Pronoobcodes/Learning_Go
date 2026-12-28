package config

import "os"

const (
	defaultPort        = "8080"
	defaultDatabaseURL = "postgres://app:password@localhost:5434/notification_service?sslmode=disable"
)

type Config struct {
	Port        string
	DatabaseURL string
}

func Load() (Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = defaultDatabaseURL
	}

	return Config{
		Port:        port,
		DatabaseURL: databaseURL,
	}, nil
}
