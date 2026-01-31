package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var cfg *Config

type Config struct {
	Version      string
	ServiceName  string
	JwtSecretKey string
	DBUrl        string
	Port         int
}

func loadConfig() {

	err := godotenv.Load()

	if err != nil {
		fmt.Println("Failed to load .env", err)
		os.Exit(1)
	}

	version := os.Getenv("VERSION")
	if version == "" {
		fmt.Println("version is required")
		os.Exit((1))
	}

	serviceName := os.Getenv("SERVICE_NAME")
	if serviceName == "" {
		fmt.Println("service name is required")
		os.Exit((1))
	}

	jwtSecretKey := os.Getenv("JWT_SECRET_KEY")
	if jwtSecretKey == "" {
		fmt.Println("secret key is required")
		os.Exit((1))
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		fmt.Println("database url is required")
		os.Exit((1))
	}

	port := os.Getenv("PORT")
	if dbURL == "" {
		fmt.Println("port url is required")
		os.Exit((1))
	}
	intPort, err := strconv.Atoi(port)
	if err != nil {
		fmt.Println("PORT must be a number")
		os.Exit(1)
	}

	cfg = &Config{
		Version:      version,
		ServiceName:  serviceName,
		JwtSecretKey: jwtSecretKey,
		DBUrl:        dbURL,
		Port:         intPort,
	}

}

func GetConfig() *Config {
	if cfg == nil {
		loadConfig()
	}
	return cfg
}
