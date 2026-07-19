package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port               string
	GinMode            string
	PostgresUri        string
	AccessTokenSecret  string
	RefreshTokenSecret string
}

func getEnv(key string) (string, error) {
	if v, exists := os.LookupEnv(key); exists {
		return v, nil
	}
	return "", fmt.Errorf("Missing env.%s", key)
}

func Load() (*Config, error) {
	port, err := getEnv("PORT")
	if err != nil {
		port = "8080"
	}

	ginMode, err := getEnv("GIN_MODE")
	if err != nil {
		ginMode = "debug"
	}

	postgresUri, err := getEnv("POSTGRES_URI")
	if err != nil {
		return nil, err
	}

	accessTokenSecret, err := getEnv("ACCESS_TOKEN_SECRET")
	if err != nil {
		return nil, err
	}

	refreshTokenSecret, err := getEnv("REFRESH_TOKEN_SECRET")
	if err != nil {
		return nil, err
	}

	return &Config{
		Port:               port,
		GinMode:            ginMode,
		PostgresUri:        postgresUri,
		AccessTokenSecret:  accessTokenSecret,
		RefreshTokenSecret: refreshTokenSecret,
	}, nil
}
