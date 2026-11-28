package config
import (
	"fmt"
	"os"
)
type Config struct{
	Addr		string
	Env			string
	DatabaseURL	string
	RedisURL	string
	JWTSecret	string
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
		DatabaseURL: os.Getenv("Database_URL"),
		RedisURL: getenv("REDIS_URL", "redis://localhost:6379"),
		JWTSecret: os.Getenv("JWT_Secret"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("Databse_URL is required")
	}
	if cfg.JWTSecret == ""{
		return Config{}, fmt.Errorf("JWTSecret is required")
	}
	return cfg, nil
}