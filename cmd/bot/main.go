package main

import (
	"log"

	"github.com/Syedmuneer07/linkedin-automation/internal/bot"
	"github.com/Syedmuneer07/linkedin-automation/internal/config"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Validate required fields
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	// Initialize bot
	linkedInBot, err := bot.New(cfg)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}
	defer linkedInBot.Close()

	// Run bot
	if err := linkedInBot.Run(); err != nil {
		log.Fatalf("Bot execution failed: %v", err)
	}

	log.Println("✅ Automation completed successfully")
}
