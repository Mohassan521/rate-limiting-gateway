package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddress string
	RedisAddr   string
	RedisPass   string
	RedisDB     int
}

func MustLoad() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}
	
	return &Config{
		HTTPAddress: getEnv("HTTP_ADDRESS", ":8080"),
		RedisAddr: getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPass: getEnv("REDIS_PASS", ""),
		RedisDB: 0,
	}
}


func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != ""{
		return value
	}

	return defaultValue
}