package configs

import (
	"os"
)

type Config struct {
	Environment    string
	ServerPort     string
	RedisAddr      string
	RedisPassword  string
	AWSRegion      string
	AWSEndpoint    string // For LocalStack
	DynamoDBTable  string
	CacheTTL       int // seconds
}

func LoadConfig() *Config {
	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = "local"
	}

	config := &Config{
		Environment:   env,
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		AWSRegion:     getEnv("AWS_REGION", "us-east-1"),
		AWSEndpoint:   getEnv("AWS_ENDPOINT", "http://localhost:4566"), // LocalStack default
		DynamoDBTable: getEnv("DYNAMODB_TABLE", "weather-data"),
		CacheTTL:      300, // 5 minutes default
	}

	return config
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}