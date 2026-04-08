package main

import (
	"log"
	"piroBot/internal/api"
	"piroBot/internal/db"
	//"github.com/username/piroBot/internal/api"
)

func main() {
	// bot, err := api.NewBot()
	// if err = db.InitDB(); err != nil {
	// 	log.Fatal("Бот не запустился:", err)
	// }
	// defer db.Close()
	// log.Printf("Бот готов! Админ: %d", bot.Config.AdminID)

	//go bot.Run()

	log.Println("Init Bot")
	bot, err := api.NewBot()
	if err != nil {
		log.Fatal("Bot:", err)
	}
	log.Println("Bot Working")

	if err := db.InitDB(); err != nil {
		log.Fatal("Bot:", err)
	}
	log.Println("DB Working")

	defer db.Close()

	bot.Run()
}
