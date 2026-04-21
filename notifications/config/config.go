package config

import (
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	SQS SQSConfig
}

type SQSConfig struct {
	AWSRegion          string `env:"AWS_DEFAULT_REGION" envDefault:"us-east-1"`
	AWSAccessKeyID     string `env:"AWS_ACCESS_KEY_ID" envDefault:"test"`
	AWSSecretAccessKey string `env:"AWS_SECRET_ACCESS_KEY" envDefault:"test"`
	AWSEndpoint        string `env:"AWS_ENDPOINT" envDefault:"http://localhost:4566"`
	SQSQueueName       string `env:"SQS_QUEUE_NAME" envDefault:"test-queue.fifo"`
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()
	cfg := &Config{}
	err := cleanenv.ReadEnv(cfg)
	if err != nil {
		return nil, fmt.Errorf("reading env: %w", err)
	}
	return cfg, nil
}
