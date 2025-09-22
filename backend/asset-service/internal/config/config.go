package config

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	DatabaseURL string
	JWTSecret   string
	Port        int
}

func Load() *Config {
	// Load environment variables from .env if present
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file found or could not be loaded: %v", err)
	}

	// Read in environment variables
	viper.AutomaticEnv()

	// Set default values
	viper.SetDefault("PORT", 8002)
	viper.SetDefault("JWT_SECRET", "")

	return &Config{
		DatabaseURL: viper.GetString("DATABASE_URL"),
		JWTSecret:   viper.GetString("JWT_SECRET"),
		Port:        viper.GetInt("PORT"),
	}
}
