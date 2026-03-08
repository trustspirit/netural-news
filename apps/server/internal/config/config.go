package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port            string
	NewsAPIKey      string
	GNewsAPIKey     string
	OpenAIAPIKey    string
	AnthropicAPIKey string
	AIProvider      string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	aiProvider := os.Getenv("AI_PROVIDER")
	if aiProvider == "" {
		aiProvider = "openai"
	}

	return &Config{
		Port:            port,
		NewsAPIKey:      os.Getenv("NEWS_API_KEY"),
		GNewsAPIKey:     os.Getenv("GNEWS_API_KEY"),
		OpenAIAPIKey:    os.Getenv("OPENAI_API_KEY"),
		AnthropicAPIKey: os.Getenv("ANTHROPIC_API_KEY"),
		AIProvider:      aiProvider,
	}, nil
}
