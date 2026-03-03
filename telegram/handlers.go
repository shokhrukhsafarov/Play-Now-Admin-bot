package telegram

import (
	"context"
	"fmt"
	"log"

	"project/models"
	"project/telegram/common"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const (
	commandStart = "start"
)

func (b *Bot) handleCommand(message *tgbotapi.Message) error {
	b.cache.Delete(fmt.Sprintf("%v_auth", message.Chat.ID))
	b.cache.Delete(fmt.Sprintf("%v_complex", message.Chat.ID))
	b.cache.Delete(fmt.Sprintf("%v_cancel", message.Chat.ID))
	b.cache.Delete(fmt.Sprintf("%v_ids", message.Chat.ID))
	b.cache.Delete(fmt.Sprintf("%v_order", message.Chat.ID))
	b.cache.Delete(fmt.Sprintf("%v_listIds", message.Chat.ID))
	b.cache.Delete(fmt.Sprintf("%v_complex_id", message.Chat.ID))
	b.cache.Delete(fmt.Sprintf("%v_edit", message.Chat.ID))
	b.cache.Delete(fmt.Sprintf("%v_add-extra", message.Chat.ID))
	b.cache.Delete((fmt.Sprintf("%v_long-term", message.Chat.ID)))
	b.cache.Delete(fmt.Sprintf("%v_one-time", message.Chat.ID))

	switch message.Command() {
	case commandStart:
		return b.handleStartCommand(message)
	default:
		return b.handleUnknownCommand(message)
	}
}

func (b *Bot) handleStartCommand(message *tgbotapi.Message) error {
	user, err := b.pgStorage.User().GetByTelegramId(
		context.Background(),
		&models.UserTelegramId{TelegramId: fmt.Sprintf("%v", message.Chat.ID)},
	)
	if err != nil {
		return err
	}

	if user.Id == "" {
		welcomeMsg := tgbotapi.NewMessage(message.Chat.ID, b.cfg.GetText("welcome_msg", message.From.LanguageCode))
		b.bot.Send(welcomeMsg)
		return b.auth.Handler(message)
	} else {
		return common.SendMainMenu(b.bot, message, b.cfg)
	}
}

func (b *Bot) handleUnknownCommand(message *tgbotapi.Message) error {
	msg := tgbotapi.NewMessage(message.Chat.ID, b.cfg.GetText("unknown_msg_error", message.From.LanguageCode))
	_, err := b.bot.Send(msg)
	return err
}

func (b *Bot) handleError(message *tgbotapi.Message, err error) {
	fmt.Println("==================================================================================================")
	log.Println("Error ADMIN bot: ", err.Error())
	fmt.Println("==================================================================================================")

	var (
		msg          string
		languageCode = message.From.LanguageCode
	)

	switch err.Error() {
	case b.cfg.AuthError:
		msg = b.cfg.AuthError
	case b.cfg.UnknownCommand:
		msg = b.cfg.GetText("unknown_msg_error", languageCode)
	default:
		msg = b.cfg.GetText("system_error_msg", languageCode)
	}

	sendMsg := tgbotapi.NewMessage(message.Chat.ID, msg)
	sendMsg.ParseMode = tgbotapi.ModeHTML
	b.bot.Send(sendMsg)
}
