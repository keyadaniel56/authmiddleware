package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port      string
	JWTSecret string
}

var AppConfig *Config

func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}

	if AppConfig.Port==""{
		os.Setenv("Port", "8080")
	}
	AppConfig = &Config{
		Port:      os.Getenv("Port"),
		JWTSecret: os.Getenv("JWTSecret"),
	}
	log.Println("Config loaded:")
}
