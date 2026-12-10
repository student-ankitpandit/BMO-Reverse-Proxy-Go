package config

import (
	"github.com/joho/godotenv"
	"os"
)

type Config struct {
	Port         string
	Secret_Token string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	secretToken := os.Getenv("SECRET_TOKEN")
	if secretToken == "" {
		panic("Proxy authentication token is not set in the environment variables")
	}

	return &Config{
		Port:         port,
		Secret_Token: secretToken,
	}
}
