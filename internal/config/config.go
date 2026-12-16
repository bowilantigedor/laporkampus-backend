package config

import "os"

type Config struct {
	AppPort     string
	DatabaseURL string
}

func Load() Config {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/laporkampus?sslmode=disable"
	}

	return Config{
		AppPort:     port,
		DatabaseURL: dbURL,
	}
}
