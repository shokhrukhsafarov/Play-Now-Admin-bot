package auth

import (
	"errors"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type AuthState struct {
	TelegramId  string
	FullName    string
	Birthday    string
	PhoneNumber string
}

func (a *Auth) Handler(message *tgbotapi.Message) error {
	if message != nil && !message.IsCommand() {
		return a.acceptMsg(message)
	}
	return a.checkState(message)
}

func (a *Auth) checkState(message *tgbotapi.Message) error {
	authState := &AuthState{TelegramId: fmt.Sprintf("%v", message.Chat.ID)}

	value, found := a.cache.Get(fmt.Sprintf("%v_auth", message.Chat.ID))
	if !found {
		a.cache.Set(fmt.Sprintf("%v_auth", message.Chat.ID), authState)
		value = authState
	}

	authState = value.(*AuthState)
	switch {
	case authState.PhoneNumber == "":
		return a.sendPhoneNumberMsg(message)
	case authState.FullName == "":
		return a.sendFullNameMsg(message)
	case authState.Birthday == "":
		return a.sendBirthdayMsg(message)
	default:
		return a.createUser(message, authState)
	}
}

func (a *Auth) acceptMsg(message *tgbotapi.Message) error {
	value, found := a.cache.Get(fmt.Sprintf("%v_auth", message.Chat.ID))
	if !found {
		return errors.New("Auth state is not found inside acceptMsg")
	}

	authState := value.(*AuthState)

	if authState.PhoneNumber == "" && message.Contact == nil {
		sendMsg := tgbotapi.NewMessage(message.Chat.ID, a.cfg.GetText("send_phone_error_msg", message.From.LanguageCode))
		sendMsg.ParseMode = tgbotapi.ModeHTML
		_, err := a.bot.Send(sendMsg)
		return err
	}

	switch {
	case authState.PhoneNumber == "":
		return a.setPhoneNumber(message, authState)
	case authState.FullName == "":
		return a.setFullName(message, authState)
	case authState.Birthday == "":
		return a.setBirthday(message, authState)
	}

	return errors.New(a.cfg.AuthError)
}
