package config

type BotConfig struct {
	APIKey  string `json:"api_key"`  // ← Токен бота (вместо BotToken)
	AdminID int64  `json:"admin_id"` // ← ID админа
	Timeout int    `json:"timeout"`  // ← Таймаут в секундах
}
