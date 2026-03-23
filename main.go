package main

import (
	"log"
	"piroBot/internal/api"
	//"github.com/username/piroBot/internal/api"
)

func main() {
	bot, err := api.NewBot()
	if err != nil {
		log.Fatal("Бот не запустился:", err)
	}
	log.Printf("Бот готов! Админ: %d", bot.Config.AdminID)
}
