package auth

import (
	"project/config"
	"project/storage"
	"project/storage/cache"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Auth struct {
	bot       *tgbotapi.BotAPI
	cfg       *config.Config
	pgStorage storage.StorageI
	cache     *cache.Cache
}

func NewAuth(bot *tgbotapi.BotAPI, cfg *config.Config, pgStorage storage.StorageI, cache *cache.Cache) *Auth {
	return &Auth{
		bot:       bot,
		cfg:       cfg,
		pgStorage: pgStorage,
		cache:     cache,
	}
}
