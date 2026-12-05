package config
import (
	"fmt"
	"os"
)
type Config struct {
	Addr        string
	Env         string
	DatabaseURL string
	RedisURL    string
	JWTSecret   string

	BaseURL     string
	FrontendURL string

	GitHubClientID     string
	GitHubClientSecret string
	GoogleClientID     string
	GoogleClientSecret string
}
func getenv(key, fallback string) string{
	if v, ok := os.LookupEnv(key); ok{
		return v
	}
	return fallback
}
func Load() (Config, error){
	cfg := Config{
		Addr:		getenv("ADDR", ":8080"),
		Env:		getenv("APP_ENV", "dev"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisURL: getenv("REDIS_URL", "redis://localhost:6379"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		BaseURL:     getenv("BASE_URL", "http://localhost:8080"),
		FrontendURL: getenv("FRONTEND_URL", "http://localhost:5173"),

		GitHubClientID:     os.Getenv("GITHUB_CLIENT_ID"),
		GitHubClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("Databse_URL is required")
	}
	if cfg.JWTSecret == ""{
		return Config{}, fmt.Errorf("JWTSECRET is required")
	}
	return cfg, nil
}