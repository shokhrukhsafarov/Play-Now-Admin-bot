package order

import (
	"context"
	"errors"
	"fmt"
	"project/models"
	"project/util"
	"time"

	"github.com/elliotchance/orderedmap"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/spf13/cast"
)

type OneTime struct {
	ComplexId     string
	Date          time.Time
	TimeSlots     orderedmap.OrderedMap
	PaymentMethod string
	Phone         string
}

func (o *Order) SendTimeSlotDateMenu(query *tgbotapi.CallbackQuery) error {
	value, found := o.cache.Get(fmt.Sprintf("%v_complex_id", query.Message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	oneTimeState := &OneTime{}
	oneTimeValue, found := o.cache.Get(fmt.Sprintf("%v_one-time", query.Message.Chat.ID))
	if !found {
		oneTimeState.Date = time.Now().Add(5 * time.Hour)
		oneTimeState.ComplexId = cast.ToString(value)
		oneTimeState.TimeSlots = *orderedmap.NewOrderedMap()
		o.cache.Set(fmt.Sprintf("%v_one-time", query.Message.Chat.ID), oneTimeState)
	} else {
		oneTimeState = oneTimeValue.(*OneTime)
	}

	date := oneTimeState.Date.Format("2006-01-02")
	freeTimeSlots, err := o.pgStorage.Order().GetFreeTimeSlots(
		context.Background(),
		&models.GetFreeTimeSlotsRequest{
			Date:      date,
			ComplexId: cast.ToString(value),
		},
	)
	if err != nil {
		return err
	}
	oneTimeState.TimeSlots = *orderedmap.NewOrderedMap()

	var row []tgbotapi.InlineKeyboardButton
	var keyboard [][]tgbotapi.InlineKeyboardButton

	for i, slot := range freeTimeSlots.FreeTimeSlots {
		oneTimeState.TimeSlots.Set(slot, false)
		row = append(row, tgbotapi.NewInlineKeyboardButtonData(
			slot, fmt.Sprintf("one-slot_%v", slot),
		))
		if (i+1)%3 == 0 || i == len(freeTimeSlots.FreeTimeSlots)-1 {
			keyboard = append(keyboard, row)
			row = []tgbotapi.InlineKeyboardButton{}
		}
	}

	o.cache.Set(fmt.Sprintf("%v_one-time", query.Message.Chat.ID), oneTimeState)

	row = append(row, tgbotapi.NewInlineKeyboardButtonData("◀️", "prev"))
	row = append(row, tgbotapi.NewInlineKeyboardButtonData("▶️", "next"))
	keyboard = append(keyboard, row)

	sendMsg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, "📅 "+oneTimeState.Date.Format("02-01-2006"))
	sendMsg.ReplyMarkup = &tgbotapi.InlineKeyboardMarkup{InlineKeyboard: keyboard}
	_, err = o.bot.Send(sendMsg)
	return err
}

func (o *Order) SendPrev(query *tgbotapi.CallbackQuery) error {
	oneTimeValue, found := o.cache.Get(fmt.Sprintf("%v_one-time", query.Message.Chat.ID))
	if !found {
		return errors.New("not found")
	}
	oneTimeState := oneTimeValue.(*OneTime)
	dateToCheck := oneTimeState.Date.Truncate(24 * time.Hour)
	currentDate := time.Now().Add(5 * time.Hour).In(dateToCheck.Location()).Truncate(24 * time.Hour)

	if !dateToCheck.Equal(currentDate) {
		oneTimeState.Date = oneTimeState.Date.AddDate(0, 0, -1)
		o.cache.Set(fmt.Sprintf("%v_one-time", query.Message.Chat.ID), oneTimeState)
		return o.SendTimeSlotDateMenu(query)
	}
	return nil
}

func (o *Order) SendNext(query *tgbotapi.CallbackQuery) error {
	oneTimeValue, found := o.cache.Get(fmt.Sprintf("%v_one-time", query.Message.Chat.ID))
	if !found {
		return errors.New("not found")
	}
	oneTimeState := oneTimeValue.(*OneTime)
	oneTimeState.Date = oneTimeState.Date.AddDate(0, 0, 1)
	o.cache.Set(fmt.Sprintf("%v_one-time", query.Message.Chat.ID), oneTimeState)
	return o.SendTimeSlotDateMenu(query)
}

func (o *Order) SetOneTimeSlot(query *tgbotapi.CallbackQuery, slot string) error {
	oneTimeValue, found := o.cache.Get(fmt.Sprintf("%v_one-time", query.Message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	oneTimeState := oneTimeValue.(*OneTime)
	v, _ := oneTimeState.TimeSlots.Get(slot)
	if cast.ToBool(v) {
		oneTimeState.TimeSlots.Set(slot, false)
	} else {
		oneTimeState.TimeSlots.Set(slot, true)
	}

	o.cache.Set(fmt.Sprintf("%v_one_time", query.Message.Chat.ID), oneTimeState)

	var (
		row      = []tgbotapi.InlineKeyboardButton{}
		keyboard = [][]tgbotapi.InlineKeyboardButton{}
		count    = 0
		flag     = false
	)
	for el := oneTimeState.TimeSlots.Front(); el != nil; el = el.Next() {
		if cast.ToBool(el.Value) {
			flag = true
			row = append(row, tgbotapi.NewInlineKeyboardButtonData(
				fmt.Sprintf("✅ %v", el.Key), fmt.Sprintf("one-slot_%v", el.Key),
			))
		} else {
			row = append(row, tgbotapi.NewInlineKeyboardButtonData(
				fmt.Sprintf("%v", el.Key), fmt.Sprintf("one-slot_%v", el.Key),
			))
		}
		if (count+1)%3 == 0 || count == oneTimeState.TimeSlots.Len()-1 {
			keyboard = append(keyboard, row)
			row = []tgbotapi.InlineKeyboardButton{}
		}
		count++
	}

	row = append(row, tgbotapi.NewInlineKeyboardButtonData("◀️", "prev"))
	if flag {
		row = append(row, tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("next_msg", query.From.LanguageCode), "new-one-time"))
	}
	row = append(row, tgbotapi.NewInlineKeyboardButtonData("▶️", "next"))
	keyboard = append(keyboard, row)

	sendMsg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, "📅 "+oneTimeState.Date.Format("02-01-2006"))
	sendMsg.ReplyMarkup = &tgbotapi.InlineKeyboardMarkup{InlineKeyboard: keyboard}
	_, err := o.bot.Send(sendMsg)
	return err
}

func (o *Order) SendPhoneNumber(query *tgbotapi.CallbackQuery) error {
	sendMsg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, o.cfg.GetText("ask_client_phone_msg", query.From.LanguageCode))
	sendMsg.ParseMode = "HTML"
	_, err := o.bot.Send(sendMsg)
	return err
}

func (o *Order) SetOnePhoneNumber(message *tgbotapi.Message) error {
	oneTimeValue, found := o.cache.Get(fmt.Sprintf("%v_one-time", message.Chat.ID))
	if !found {
		return errors.New("not found")
	}
	oneTimeState := oneTimeValue.(*OneTime)

	flag := false
	for el := oneTimeState.TimeSlots.Front(); el != nil; el = el.Next() {
		if cast.ToBool(el.Value) {
			flag = true
		}
	}
	if !flag {
		return errors.New(o.cfg.UnknownCommand)
	}

	phone := message.Text
	if !util.IsValidPhone(phone) {
		msg := tgbotapi.NewMessage(message.Chat.ID, o.cfg.GetText("wrong_phone_number_msg", message.From.LanguageCode))
		_, err := o.bot.Send(msg)
		return err
	}

	oneTimeState.Phone = phone

	var row []tgbotapi.InlineKeyboardButton
	row = append(row, tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("plastic_card_msg", message.From.LanguageCode), "card"))
	row = append(row, tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("cash_msg", message.From.LanguageCode), "cash"))

	sendMsg := tgbotapi.NewMessage(message.Chat.ID, o.cfg.GetText("choose_payment_method", message.From.LanguageCode))
	sendMsg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(row)
	_, err := o.bot.Send(sendMsg)
	return err
}

func (o *Order) SetPaymentMethod(query *tgbotapi.CallbackQuery) error {

	oneTimeValue, found := o.cache.Get(fmt.Sprintf("%v_one-time", query.Message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	oneTimeState := oneTimeValue.(*OneTime)
	oneTimeState.PaymentMethod = query.Data

	timeSlots := []string{}

	for el := oneTimeState.TimeSlots.Front(); el != nil; el = el.Next() {
		if cast.ToBool(el.Value) {
			timeSlots = append(timeSlots, cast.ToString(el.Key))
		}
	}

	_, err := o.pgStorage.Order().Create(
		context.Background(),
		&models.CreateOrder{
			OwnerId:       fmt.Sprintf("%v", query.Message.Chat.ID),
			Date:          oneTimeState.Date.Format("2006-01-02"),
			Time:          timeSlots,
			PaymentMethod: models.PaymentMethod(oneTimeState.PaymentMethod),
			ComplexId:     oneTimeState.ComplexId,
			PhoneNumber:   oneTimeState.Phone,
		},
	)
	if err != nil {
		return errors.New("something went wrong")
	}

	sendMsg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, o.cfg.GetText("reserve_success_msg", query.From.LanguageCode))
	_, err = o.bot.Send(sendMsg)
	return err
}
