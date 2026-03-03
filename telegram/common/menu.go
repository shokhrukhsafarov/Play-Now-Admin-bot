package common

import (
	"project/config"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func SendMainMenu(bot *tgbotapi.BotAPI, message *tgbotapi.Message, cfg *config.Config) error {
	var (
		mainMenuMsg        = cfg.GetText("main_menu_msg", message.From.LanguageCode)
		createComplexMsg   = cfg.GetText("create_complex_msg", message.From.LanguageCode)
		complexListMsg     = cfg.GetText("complex_list_msg", message.From.LanguageCode)
		activeRequestsMsg  = cfg.GetText("active_requests_msg", message.From.LanguageCode)
		historyRequestsMsg = cfg.GetText("history_requests_msg", message.From.LanguageCode)
		longTermMsg        = cfg.GetText("long_term_msg", message.From.LanguageCode)
		extraLessonsMsg    = cfg.GetText("extra_lesson_msg", message.From.LanguageCode)
	)

	var menuKeyboard = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(longTermMsg),
			tgbotapi.NewKeyboardButton(extraLessonsMsg),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(activeRequestsMsg),
			tgbotapi.NewKeyboardButton(complexListMsg),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(historyRequestsMsg),
			tgbotapi.NewKeyboardButton(createComplexMsg),
		),
	)

	msg := tgbotapi.NewMessage(message.Chat.ID, mainMenuMsg)
	msg.ReplyMarkup = menuKeyboard
	_, err := bot.Send(msg)
	return err
}
