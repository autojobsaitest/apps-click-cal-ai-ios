package config

import (
	"fmt"
	"os"
)

type Config struct {
	OpenAIAPIKey string
	Port         string
}

func Load() (Config, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return Config{}, fmt.Errorf("OPENAI_API_KEY environment variable is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return Config{
		OpenAIAPIKey: apiKey,
		Port:         port,
	}, nil
}
