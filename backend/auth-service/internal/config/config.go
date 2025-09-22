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
	// Load .env if present
	if err := godotenv.Load(); err != nil {
		log.Printf(".env file not found or could not be loaded: %v", err)
	}

	viper.AutomaticEnv() // read in environment variables

	return &Config{
		DatabaseURL: viper.GetString("DATABASE_URL"),
		JWTSecret:   viper.GetString("JWT_SECRET"),
		Port:        viper.GetInt("PORT"),
	}
}
