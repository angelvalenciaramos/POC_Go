package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config holds all configuration values for the Stock Service.
// Each field maps to an environment variable loaded from the .env file.
type Config struct {
	Server   ServerConfig
	Postgres PostgresConfig
	Redis    RedisConfig
	RabbitMQ RabbitMQConfig
}

type ServerConfig struct {
	Port string
}

type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

// DSN (Data Source Name) builds the PostgreSQL connection string
// pgx uses this format to connect
func (p PostgresConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		p.Host, p.Port, p.User, p.Password, p.DBName,
	)
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

// Addr returns host:port for the Redis client
func (r RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%s", r.Host, r.Port)
}

type RabbitMQConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Exchange string

	// Routing keys this service publishes to
	RoutingKeyStockLow string // e.g. "stock.low"

	// Queues this service listens on
	QueueSaleCreated    string // e.g. "stock-service.sale-created.queue"
	QueueRestockCreated string // e.g. "stock-service.restock-created.queue"
}

// URL builds the RabbitMQ AMQP connection string
func (r RabbitMQConfig) URL() string {
	return fmt.Sprintf(
		"amqp://%s:%s@%s:%s/",
		r.User, r.Password, r.Host, r.Port,
	)
}

// Load reads the .env file and populates the Config struct.
// If a .env file is not found it falls back to actual environment variables
// which is useful when deploying to a server or container.
func Load() *Config {
	// Try to load .env — don't crash if it's missing (e.g. in production)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from environment variables")
	}

	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8083"),
		},
		Postgres: PostgresConfig{
			Host:     getEnv("POSTGRES_HOST", "localhost"),
			Port:     getEnv("POSTGRES_PORT", "5432"),
			User:     getEnv("POSTGRES_USER", "postgres"),
			Password: getEnv("POSTGRES_PASSWORD", "local123"),
			DBName:   getEnv("POSTGRES_DB", "stock_db"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       0,
		},
		RabbitMQ: RabbitMQConfig{
			Host:                getEnv("RABBITMQ_HOST", "localhost"),
			Port:                getEnv("RABBITMQ_PORT", "5672"),
			User:                getEnv("RABBITMQ_USER", "guest"),
			Password:            getEnv("RABBITMQ_PASSWORD", "guest"),
			Exchange:            getEnv("RABBITMQ_EXCHANGE", "coffee-shop.exchange"),
			RoutingKeyStockLow:  getEnv("RABBITMQ_ROUTING_KEY_STOCK_LOW", "stock.low"),
			QueueSaleCreated:    getEnv("RABBITMQ_QUEUE_SALE_CREATED", "stock-service.sale-created.queue"),
			QueueRestockCreated: getEnv("RABBITMQ_QUEUE_RESTOCK_CREATED", "stock-service.restock-created.queue"),
		},
	}
}

// getEnv reads an environment variable by key.
// If the variable is not set it returns the fallback value.
// This means the app works out of the box locally without a .env file.
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
