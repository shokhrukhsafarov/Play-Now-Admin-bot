package request

import (
	"project/config"
	"project/storage"
	"project/storage/cache"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Request struct {
	bot       *tgbotapi.BotAPI
	cfg       *config.Config
	pgStorage storage.StorageI
	cache     *cache.Cache
}

func NewRequest(bot *tgbotapi.BotAPI, cfg *config.Config, pgStorage storage.StorageI, cache *cache.Cache) *Request {
	return &Request{
		bot:       bot,
		cfg:       cfg,
		pgStorage: pgStorage,
		cache:     cache,
	}
}