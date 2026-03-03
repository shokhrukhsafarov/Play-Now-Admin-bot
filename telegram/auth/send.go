package auth

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (a *Auth) sendPhoneNumberMsg(message *tgbotapi.Message) error {
	var (
		sharePhoneNumberMsg = a.cfg.GetText("share_phone_number_msg", message.From.LanguageCode)
		sendPhoneNumberMsg  = a.cfg.GetText("send_phone_number_msg", message.From.LanguageCode)
	)

	msg := tgbotapi.NewMessage(message.Chat.ID, sendPhoneNumberMsg)
	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButtonContact(sharePhoneNumberMsg),
		),
	)

	msg.ParseMode = tgbotapi.ModeHTML
	_, err := a.bot.Send(msg)
	return err
}

func (a *Auth) sendFullNameMsg(message *tgbotapi.Message) error {
	var (
		fullNameMsg = a.cfg.GetText("full_name_msg", message.From.LanguageCode)
	)
	msg := tgbotapi.NewMessage(message.Chat.ID, fullNameMsg)
	msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
	_, err := a.bot.Send(msg)
	return err
}

func (a *Auth) sendBirthdayMsg(message *tgbotapi.Message) error {
	var (
		birthdayMsg = a.cfg.GetText("birthday_msg", message.From.LanguageCode)
	)
	msg := tgbotapi.NewMessage(message.Chat.ID, birthdayMsg)
	_, err := a.bot.Send(msg)
	return err
}
