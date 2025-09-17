package config

import (
	"github.com/joho/godotenv"
	"github.com/labstack/gommon/log"
)

// Load Variable from .env file using github.com/joho/godotenv lib.
func ContextLoad() {
	var err error = godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}
