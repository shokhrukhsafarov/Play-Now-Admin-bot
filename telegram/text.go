package telegram

import (
	"errors"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *Bot) textHandler(message *tgbotapi.Message) error {
	if message.Text == b.cfg.GetText("active_requests_msg", message.From.LanguageCode) {
		b.deleteState(message.Chat.ID)
		return b.request.GetListActiveRequest(message)
	} else if message.Text == b.cfg.GetText("history_requests_msg", message.From.LanguageCode) {
		b.deleteState(message.Chat.ID)
		return b.request.GetListHistoryRequest(message)
	} else if message.Text == b.cfg.GetText("create_complex_msg", message.From.LanguageCode) {
		b.deleteState(message.Chat.ID)
		return b.stadium.Handler(message)
	} else if message.Text == b.cfg.GetText("complex_list_msg", message.From.LanguageCode) {
		b.deleteState(message.Chat.ID)
		return b.stadium.ListStadium(message)
	} else if message.Text == b.cfg.GetText("long_term_msg", message.From.LanguageCode) {
		b.deleteState(message.Chat.ID)
		return b.order.GetListLongTerm(message)
	} else if message.Text == b.cfg.GetText("extra_lesson_msg", message.From.LanguageCode) {
		b.deleteState(message.Chat.ID)
		return b.order.GetListExtraLesson(message)
	} else if message.Photo != nil {
		return b.stadium.SetPicture(message)
	}

	_, found := b.cache.Get(fmt.Sprintf("%v_auth", message.Chat.ID))
	if found {
		return b.auth.Handler(message)
	}

	_, found = b.cache.Get(fmt.Sprintf("%v_complex", message.Chat.ID))
	if found && message.Photo != nil {
		return b.stadium.SetPicture(message)
	} else if found {
		return b.stadium.Handler(message)
	}

	_, found = b.cache.Get(fmt.Sprintf("%v_cancel", message.Chat.ID))
	if found {
		return b.request.CancelRequest(message)
	}

	_, found = b.cache.Get(fmt.Sprintf("%v_long-term", message.Chat.ID))
	if found {
		return b.order.SetPhoneNumber(message)
	}

	_, found = b.cache.Get(fmt.Sprintf("%v_one-time", message.Chat.ID))
	if found {
		return b.order.SetOnePhoneNumber(message)
	}

	_, found = b.cache.Get(fmt.Sprintf("%v_edit", message.Chat.ID))
	if found {
		return b.stadium.EditHandler(message)
	}

	_, found = b.cache.Get(fmt.Sprintf("%v_add-extra", message.Chat.ID))
	if found {
		return errors.New(b.cfg.UnknownCommand)
	}

	b.deleteState(message.Chat.ID)
	return errors.New(b.cfg.UnknownCommand)
}

func (b *Bot) deleteState(chatId int64) {
	b.cache.Delete((fmt.Sprintf("%v_long-term", chatId)))
	b.cache.Delete(fmt.Sprintf("%v_one-time", chatId))
	b.cache.Delete(fmt.Sprintf("%v_listIds", chatId))
	b.cache.Delete(fmt.Sprintf("%v_edit", chatId))
	b.cache.Delete(fmt.Sprintf("%v_add-extra", chatId))
	b.cache.Delete(fmt.Sprintf("%v_ids", chatId))
	b.cache.Delete(fmt.Sprintf("%v_cancel", chatId))
}
