package main

import (
	"os"
	"log"

	"github.com/joho/godotenv"
	bot "github.com/jereme-yang/os-bot/internal/bot"
)

func main() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	bot.BotToken = os.Getenv("DISCORD_BOT_TOKEN")
	bot.Run() // call the run function of bot/bot.go
}