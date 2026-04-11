package config

import (
	"log"
	"os"
	"sync"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

var (
	instance *Config
	once     sync.Once
)

// DBConfig holds database connection details
type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// ImmutableConfig defines the read-only interface for accessing configuration
//
//go:generate mockgen -destination=../../files/mocks/config/config_mock.go -package=config_mock github.com/rohanchauhan02/taskflow-rohanchauhan/backend/internal/config ImmutableConfig
type ImmutableConfig interface {
	GetPort() int
	GetDBConf() DBConfig
	GetJWTSecret() string
	GetJWTExpiryHrs() int
	GetBcryptCost() int
}

// Config holds all application configuration
type Config struct {
	Port int `envconfig:"BE_PORT" default:"8080"`
	// Database
	DBHost     string `envconfig:"DB_HOST" default:"localhost"`
	DBPort     string `envconfig:"DB_PORT" default:"5432"`
	DBUser     string `envconfig:"DB_USER" default:"postgres"`
	DBPassword string `envconfig:"DB_PASSWORD" default:"password123"`
	DBName     string `envconfig:"DB_NAME" default:"taskflow"`
	DBSSLMode  string `envconfig:"DB_SSLMODE" default:"disable"`

	// Auth
	JWTSecret    string `envconfig:"JWT_SECRET" required:"true"`
	JWTExpiryHrs int    `envconfig:"JWT_EXPIRY_HOURS" default:"24"`
	BcryptCost   int    `envconfig:"BCRYPT_COST" default:"12"`
}

func (c *Config) GetPort() int {
	return c.Port
}

func (c *Config) GetDBConf() DBConfig {
	return DBConfig{
		Host:     c.DBHost,
		Port:     c.DBPort,
		User:     c.DBUser,
		Password: c.DBPassword,
		Name:     c.DBName,
		SSLMode:  c.DBSSLMode,
	}
}

func (c *Config) GetJWTSecret() string {
	return c.JWTSecret
}

func (c *Config) GetJWTExpiryHrs() int {
	return c.JWTExpiryHrs
}

func (c *Config) GetBcryptCost() int {
	return c.BcryptCost
}

// Load initializes and returns the immutable configuration
func Load() (ImmutableConfig, error) {
	var err error

	once.Do(func() {
		_ = godotenv.Load()

		cfg := Config{}
		if err = envconfig.Process("", &cfg); err != nil {
			log.Printf("Error loading configuration: %v", err)
			return
		}

		instance = &cfg
	})

	if err != nil {
		return nil, err
	}

	if instance == nil {
		return nil, os.ErrInvalid
	}

	return instance, nil
}

// MustLoad loads configuration or panics (for use in init() or main())
func MustLoad() (ImmutableConfig, error) {
	cfg, err := Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	return cfg, err
}
