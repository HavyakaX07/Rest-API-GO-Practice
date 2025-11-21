package config

import (
	"flag"
	"log"
	"os"
	"sync"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type ServerConfig struct {
	Host string `yaml:"host"`
	Port string `yaml:"port"`
}

type DatabaseConfig struct {
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Dbname   string `yaml:"dbname"`
}
type Config struct {
	Env      string         `yaml:"env"`
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
}

var (
	instance *Config
	once     sync.Once
)

func MustLoadConfig() *Config {
	once.Do(func() {
		instance = loadConfig()
	})
	return instance
}

func loadConfig() *Config {
	// Implementation for loading configuration from a file or environment variables
	// Check config path from env then from command argument if not found
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found or error loading .env file, proceeding with environment variables")
	}
	var configPath string
	configPath = os.Getenv("CONFIG_PATH")
	// Log the path
	log.Println("Using config path:", configPath)
	if configPath == "" {
		flags := flag.String("config", "config.yaml", "Path to config file")
		flag.Parse()
		configPath = *flags
		if configPath == "" {
			log.Fatal("Config path not provided")
		}
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("Config file not found at path: %s", configPath)
	}

	var config Config
	err1 := cleanenv.ReadConfig(configPath, &config)
	if err1 != nil {
		log.Fatalf("Failed to read config file: %v", err1)
	}

	return &config
}
