package config

import "os"

const (
	defaultPort                 = "8080"
	defaultDatabaseURL          = "postgres://app:password@localhost:5433/url_shortener?sslmode=disable"
	defaultAnalyticsGRPCAddress = "localhost:9090"
)

type Config struct {
	DatabaseURL          string
	Port                 string
	AnalyticsGRPCAddress string
}

func Load() (Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = defaultDatabaseURL
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	analyticsAddress := os.Getenv("ANALYTICS_GRPC_ADDRESS")
	if analyticsAddress == "" {
		analyticsAddress = defaultAnalyticsGRPCAddress
	}

	return Config{
		DatabaseURL:          databaseURL,
		Port:                 port,
		AnalyticsGRPCAddress: analyticsAddress,
	}, nil
}
