package config

import (
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Postgres PostgresConfig `yaml:"postgres"`
	SQS      SQSConfig
}

type PostgresConfig struct {
	Host            string        `env:"POSTGRES_HOST" envDefault:"localhost"`
	Port            string        `env:"POSTGRES_PORT" envDefault:"5432"`
	Username        string        `env:"POSTGRES_USER" envDefault:"postgres"`
	Password        string        `env:"POSTGRES_PASSWORD" envDefault:"root"`
	DBName          string        `env:"POSTGRES_DB" envDefault:"test-uni"`
	SSLMode         string        `yaml:"ssl_mode" envDefault:"disable"`
	MaxOpenConns    int           `yaml:"max_open_conns" envDefault:"25"`
	MaxIdleConns    int           `yaml:"max_idle_conns" envDefault:"10"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" envDefault:"5m"`
	ConnMaxIdleTime time.Duration `yaml:"conn_max_idle_time" envDefault:"2m"`
}

type SQSConfig struct {
	AWSRegion          string `env:"AWS_DEFAULT_REGION" envDefault:"us-east-1"`
	AWSAccessKeyID     string `env:"AWS_ACCESS_KEY_ID" envDefault:"test"`
	AWSSecretAccessKey string `env:"AWS_SECRET_ACCESS_KEY" envDefault:"test"`
	AWSEndpoint        string `env:"AWS_ENDPOINT" envDefault:"http://localhost:4566"`
	SQSQueueName       string `env:"SQS_QUEUE_NAME" envDefault:"test-queue.fifo"`
}

type ServerConfig struct {
	Port               string        `yaml:"port" envDefault:"8080"`
	EventPollInterval  time.Duration `yaml:"event_poll_interval" envDefault:"2m"`
	EventPollBatchSize int           `yaml:"event_poll_batch_size" envDefault:"50"`
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()
	cfg := &Config{}
	err := cleanenv.ReadConfig("config.yaml", cfg)
	if err != nil {
		return nil, fmt.Errorf("reading env: %w", err)
	}
	return cfg, nil
}
