package telegram

import (
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *Bot) queryHandler(query *tgbotapi.CallbackQuery) error {

	callback := tgbotapi.NewCallback(query.ID, "")
	if _, err := b.bot.Request(callback); err != nil {
		return err
	}

	var (
		state string
	)
	stringArr := strings.Split(query.Data, "_")
	state = stringArr[0]

	if state == "accept-request" {
		return b.request.AcceptRequest(stringArr[1], query)
	} else if state == "cancel-request" {
		return b.request.AskWhyCancel(stringArr[1], query)
	} else if state == "delete-long" {
		return b.order.DeleteLongTerm(stringArr[1], query)
	} else if state == "delete-extra" {
		return b.order.DeleteExtraLesson(stringArr[1], query)
	} else if state == "edit" {
		return b.stadium.EditMenu(stringArr[1], query)
	} else if state == "edit-name" {
		return b.stadium.EditName(query)
	} else if state == "edit-price" {
		return b.stadium.EditPrice(query)
	} else if state == "edit-time" {
		return b.stadium.EditTime(query)
	} else if state == "edit-phone" {
		return b.stadium.EditPhone(query)
	} else if state == "edit-card" {
		return b.stadium.EditCard(query)
	} else if state == "add-extra-lesson" {
		return b.stadium.ExtraLesson(query)
	} else if state == "day" {
		return b.stadium.SetDay(stringArr[1], query)
	} else if state == "extra-slot" {
		return b.stadium.SetTimeSlot(query, stringArr[1])
	} else if state == "new-extra-lesson" {
		return b.stadium.AddExtraLesson(query)
	} else if state == "reserve" {
		return b.order.SendMenu(stringArr[1], query)
	} else if state == "long-term" {
		return b.order.SendDayWeekMenu(query)
	} else if state == "long-day" {
		return b.order.SetDay(stringArr[1], query)
	} else if state == "long-slot" {
		return b.order.SetTimeSlot(query, stringArr[1])
	} else if state == "new-long-term" {
		return b.order.AddLongTerm(query)
	} else if state == "one-time" {
		return b.order.SendTimeSlotDateMenu(query)
	} else if state == "prev" {
		return b.order.SendPrev(query)
	} else if state == "next" {
		return b.order.SendNext(query)
	} else if state == "one-slot" {
		return b.order.SetOneTimeSlot(query, stringArr[1])
	} else if state == "new-one-time" {
		return b.order.SendPhoneNumber(query)
	} else if state == "card" || state == "cash" {
		return b.order.SetPaymentMethod(query)
	}

	return nil
}
