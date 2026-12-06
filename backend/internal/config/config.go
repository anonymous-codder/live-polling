package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	MongoURI       string
	RedisURL       string
	JWTSecret      string
	ClientOrigins  []string // allowed website addresses (CORS)
	ClientIPHeader string   // header that carries the visitor's real IP, if the host provides one
	TrustedProxies []string
	DebugIP        bool // enables a temporary route that shows how visitor IPs arrive
}

func Load() Config {
	_ = godotenv.Load()

	cfg := Config{
		Port:           get("PORT", "8080"),
		MongoURI:       get("MONGO_URI", "mongodb://localhost:27017"),
		RedisURL:       get("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:      get("JWT_SECRET", ""),
		ClientOrigins:  splitOrigins(get("CLIENT_ORIGIN", "http://localhost:5173")),
		ClientIPHeader: get("CLIENT_IP_HEADER", ""),
		TrustedProxies: splitList(get("TRUSTED_PROXIES", "")),
		DebugIP:        get("DEBUG_IP", "") == "true",
	}
	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET is required and must be at least 32 characters")
	}
	return cfg
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

// splitOrigins also removes a trailing slash, which is an easy mistake when copying URLs.
func splitOrigins(s string) []string {
	parts := splitList(s)
	for i, p := range parts {
		parts[i] = strings.TrimRight(p, "/")
	}
	return parts
}