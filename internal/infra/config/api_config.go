package config

import (
	"os"
	"path"
	"strings"

	"github.com/joho/godotenv"
)

type APIConfig struct {
	ServerHost  string
	ServerPort  string
	APIBaseURL  string
	Environment string
	FullBaseURL string
}

func LoadAPIConfig() (*APIConfig, error) {
	if err := godotenv.Load(); err != nil {
	}

	config := &APIConfig{
		ServerHost:  getEnv("SERVER_HOST", "localhost"),
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		APIBaseURL:  normalizeBaseURL(getEnv("API_BASE_URL", "/api/v1/pessoas/")),
		Environment: getEnv("API_ENV", "development"),
	}

	config.FullBaseURL = buildFullBaseURL(config)

	return config, nil
}

func normalizeBaseURL(baseURL string) string {
	url := strings.TrimSpace(baseURL)
	if !strings.HasPrefix(url, "/") {
		url = "/" + url
	}
	return strings.TrimSuffix(url, "/")
}

func buildFullBaseURL(config *APIConfig) string {
	if config.Environment == "development" {
		return "http://" + config.ServerHost + ":" + config.ServerPort + config.APIBaseURL
	}

	return config.APIBaseURL
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func (c *APIConfig) IsDevelopment() bool {
	return c.Environment == "development"
}

func (c *APIConfig) IsProduction() bool {
	return c.Environment == "production"
}

func (c *APIConfig) GetFullEndpoint(endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)
	if !strings.HasPrefix(endpoint, "/") {
		endpoint = "/" + endpoint
	}

	if c.IsDevelopment() {
		return c.FullBaseURL + strings.TrimPrefix(endpoint, "/")
	}
	return path.Join(c.APIBaseURL, endpoint)
}
