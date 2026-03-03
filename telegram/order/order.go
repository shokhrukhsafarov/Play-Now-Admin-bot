package order

import (
	"fmt"
	"project/config"
	"project/storage"
	"project/storage/cache"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/spf13/cast"
)

type Order struct {
	bot       *tgbotapi.BotAPI
	cfg       *config.Config
	pgStorage storage.StorageI
	cache     *cache.Cache
}

func NewOrder(bot *tgbotapi.BotAPI, cfg *config.Config, pgStorage storage.StorageI, cache *cache.Cache) *Order {
	return &Order{
		bot:       bot,
		cfg:       cfg,
		pgStorage: pgStorage,
		cache:     cache,
	}
}

func (o *Order) SendMenu(complexId string, query *tgbotapi.CallbackQuery) error {
	cacheValue, found := o.cache.Get(fmt.Sprintf("%v_listIds", query.Message.Chat.ID))
	if found {
		o.cache.Delete(fmt.Sprintf("%v_listIds", query.Message.Chat.ID))
		msgIds := cast.ToIntSlice(cacheValue)
		o.deleteMsgs(query.Message.Chat.ID, msgIds)
	}

	o.cache.Set(fmt.Sprintf("%v_complex_id", query.Message.Chat.ID), complexId)

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("long_term_btn", query.From.LanguageCode), "long-term"),
			tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("one_time_btn", query.From.LanguageCode), "one-time"),
		),
	)
	msg := tgbotapi.NewMessage(query.Message.Chat.ID, o.cfg.GetText("choose_cl_type_msg", query.From.LanguageCode))
	msg.ReplyMarkup = keyboard
	_, err := o.bot.Send(msg)
	return err
}

func (o *Order) deleteMsgs(chatId int64, msgIds []int) {
	for _, v := range msgIds {
		deleteMsg := tgbotapi.NewDeleteMessage(chatId, v)
		o.bot.Send(deleteMsg)
	}
}
