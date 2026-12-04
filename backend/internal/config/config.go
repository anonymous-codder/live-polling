package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	MongoURI     string
	RedisURL     string
	JWTSecret    string
	ClientOrigin string
}

func Load() Config {
	_ = godotenv.Load()

	cfg := Config{
		Port:         get("PORT", "8080"),
		MongoURI:     get("MONGO_URI", "mongodb://localhost:27017"),
		RedisURL:     get("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:    get("JWT_SECRET", ""),
		ClientOrigin: get("CLIENT_ORIGIN", "http://localhost:5173"),
	}
	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}
	return cfg
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}