package telegram

import (
	"project/config"
	"project/storage"
	"project/storage/cache"
	"project/telegram/auth"
	"project/telegram/order"
	"project/telegram/request"
	"project/telegram/stadium"

	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Bot struct {
	bot       *tgbotapi.BotAPI
	cfg       *config.Config
	pgStorage storage.StorageI
	cache     *cache.Cache

	auth    *auth.Auth
	stadium *stadium.Complex
	request *request.Request
	order   *order.Order
}

func NewBot(
	bot *tgbotapi.BotAPI,
	cfg *config.Config,
	pgStorage storage.StorageI,
	cache *cache.Cache,
	auth *auth.Auth,
	stadium *stadium.Complex,
	request *request.Request,
	order *order.Order,
) *Bot {
	return &Bot{
		bot:       bot,
		cfg:       cfg,
		pgStorage: pgStorage,
		cache:     cache,
		auth:      auth,
		stadium:   stadium,
		request:   request,
		order:     order,
	}
}

func (b *Bot) Start() error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.bot.GetUpdatesChan(u)

	time.Sleep(time.Millisecond * 500)
	updates.Clear()

	for update := range updates {
		var err error

		if update.CallbackQuery != nil {
			err = b.queryHandler(update.CallbackQuery)
		}
		if update.Message == nil {
			continue
		} else if update.Message.IsCommand() {
			err = b.handleCommand(update.Message)
		} else if update.Message != nil {
			err = b.textHandler(update.Message)
		}

		if err != nil {
			b.handleError(update.Message, err)
		}
	}

	return nil
}
