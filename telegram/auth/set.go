package auth

import (
	"context"
	"fmt"
	"project/models"
	"project/telegram/common"

	"project/util"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (a *Auth) setPhoneNumber(message *tgbotapi.Message, authState *AuthState) error {
	phoneNumber := message.Contact.PhoneNumber
	if phoneNumber[0] != '+' {
		phoneNumber = "+" + phoneNumber
	}
	authState.PhoneNumber = phoneNumber
	a.cache.Set(fmt.Sprintf("%v_auth", message.Chat.ID), authState)

	return a.checkState(message)
}

func (a *Auth) setFullName(message *tgbotapi.Message, authState *AuthState) error {
	fullName := message.Text
	if !util.IsName(fullName) {
		sendMsg := tgbotapi.NewMessage(message.Chat.ID, a.cfg.GetText("wrong_name_msg", message.From.LanguageCode))
		sendMsg.ParseMode = tgbotapi.ModeHTML
		_, err := a.bot.Send(sendMsg)
		return err
	}

	authState.FullName = message.Text
	a.cache.Set(fmt.Sprintf("%v_auth", message.Chat.ID), authState)

	return a.checkState(message)
}

func (a *Auth) setBirthday(message *tgbotapi.Message, authState *AuthState) error {
	birthday := message.Text
	if !util.IsDate(birthday) {
		sendMsg := tgbotapi.NewMessage(message.Chat.ID, a.cfg.GetText("wrong_birthday_msg", message.From.LanguageCode))
		sendMsg.ParseMode = tgbotapi.ModeHTML
		_, err := a.bot.Send(sendMsg)
		return err
	}

	authState.Birthday = message.Text
	a.cache.Set(fmt.Sprintf("%v_auth", message.Chat.ID), authState)
	return a.checkState(message)
}

func (a *Auth) createUser(message *tgbotapi.Message, authState *AuthState) error {
	_, err := a.pgStorage.User().Create(
		context.Background(),
		&models.CreateUser{
			TelegramId:   authState.TelegramId,
			LanguageCode: message.From.LanguageCode,
			FullName:     authState.FullName,
			Birthday:     authState.Birthday,
			PhoneNumber:  authState.PhoneNumber,
		},
	)
	if err != nil {
		return err
	}

	a.cache.Delete(fmt.Sprintf("%v_auth", message.Chat.ID))

	successMsg := a.cfg.GetText("success_register_msg", message.From.LanguageCode)
	msg := tgbotapi.NewMessage(message.Chat.ID, successMsg)
	_, err = a.bot.Send(msg)
	if err != nil {
		return err
	}
	return common.SendMainMenu(a.bot, message, a.cfg)
}
