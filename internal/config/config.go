package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL        string
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
	JWTSecretKey       string
	AdminEmails        []string
	IPaymuVA           string
	IPaymuAPIKey       string
}

func LoadConfig() *Config {
	// We run go commands from the project root, so .env should be found there
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectURL:  os.Getenv("GOOGLE_REDIRECT_URL"),
		JWTSecretKey:       os.Getenv("JWT_SECRET_KEY"),
		AdminEmails:        strings.Split(os.Getenv("ADMIN_EMAILS"), ","),
		IPaymuVA:           os.Getenv("IPAYMU_VA"),
		IPaymuAPIKey:       os.Getenv("IPAYMU_API_KEY"),
	}
}
