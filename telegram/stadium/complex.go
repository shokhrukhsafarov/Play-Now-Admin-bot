package stadium

import (
	"project/config"
	"project/storage"
	"project/storage/cache"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Complex struct {
	bot     *tgbotapi.BotAPI
	cfg     *config.Config
	pgStore storage.StorageI
	cache   *cache.Cache
}

func NewComplex(bot *tgbotapi.BotAPI, cfg *config.Config, pgStore storage.StorageI, cache *cache.Cache) *Complex {
	return &Complex{
		bot:     bot,
		cfg:     cfg,
		pgStore: pgStore,
		cache:   cache,
	}
}
