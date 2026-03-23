package api

import (
	"encoding/json"
	"fmt"
	"os"

	"piroBot/internal/config"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Bot struct {
	API    *tgbotapi.BotAPI
	Config *config.BotConfig
}

func ReadConfig() (*config.BotConfig, error) {
	data, err := os.ReadFile("config.json")
	if err != nil {
		return nil, fmt.Errorf("не получается прочесть config.json: %w", err)
	}

	var cnf config.BotConfig

	if err := json.Unmarshal(data, &cnf); err != nil {
		return nil, fmt.Errorf("не могу разобрать JSON: %w", err)
	}
	return &cnf, nil
}

func NewBot() (*Bot, error) { // ← Возвращаем (*Bot, error)
	config, err := ReadConfig()
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения конфига: %w", err)
	}

	// config.APIKey ← ПРАВИЛЬНОЕ имя поля
	botAPI, err := tgbotapi.NewBotAPI(config.APIKey)
	if err != nil {
		return nil, fmt.Errorf("не могу создать бота: %w", err)
	}

	return &Bot{
		API:    botAPI,
		Config: config,
	}, nil
}
