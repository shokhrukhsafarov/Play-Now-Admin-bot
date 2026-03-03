package order

import (
	"context"
	"errors"
	"fmt"
	"project/models"
	"project/util"
	"strings"

	"github.com/elliotchance/orderedmap"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/spf13/cast"
)

func (o *Order) GetListLongTerm(message *tgbotapi.Message) error {
	var (
		chatId = message.Chat.ID
	)

	longTerms, err := o.pgStorage.LongTerm().GetList(
		context.Background(),
		&models.GetListLongTermRequest{
			OwnerId: fmt.Sprintf("%v", chatId),
		},
	)
	if err != nil {
		return err
	}

	if longTerms.Count == 0 {
		sendMsg := tgbotapi.NewMessage(chatId, o.cfg.GetText("no_clients_msg", message.From.LanguageCode))
		_, err := o.bot.Send(sendMsg)
		return err
	}

	for _, v := range longTerms.LongTerms {
		timeSlots := strings.Join(v.Time, ", ")

		text := fmt.Sprintf(
			"%v: %v\n\n%v: %v\n%v: %v\n%v: %v",
			o.cfg.GetText("stadium_name_msg", message.From.LanguageCode),
			v.Complex.Name,
			o.cfg.GetText("day_msg", message.From.LanguageCode),
			o.cfg.GetText(string(v.Day), message.From.LanguageCode),
			o.cfg.GetText("time_msg", message.From.LanguageCode),
			timeSlots,
			o.cfg.GetText("phone_number_msg", message.From.LanguageCode),
			v.PhoneNumber,
		)

		inlineKeyboard := tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("delete_client_btn", message.From.LanguageCode), fmt.Sprintf("delete-long_%v", v.Id)),
			),
		)

		msg := tgbotapi.NewMessage(chatId, text)
		msg.ParseMode = "HTML"
		msg.ReplyMarkup = inlineKeyboard
		_, err := o.bot.Send(msg)
		if err != nil {
			return err
		}
	}

	return nil
}

func (o *Order) DeleteLongTerm(longTermId string, query *tgbotapi.CallbackQuery) error {
	_, err := o.pgStorage.LongTerm().Delete(
		context.Background(),
		&models.LongTermPrimaryKey{
			Id: longTermId,
		},
	)
	if err != nil {
		return err
	}

	deleteMsg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, o.cfg.GetText("success_long_delete_msg", query.From.LanguageCode))
	o.bot.Send(deleteMsg)
	return nil
}

type LongTerm struct {
	ComplexId   string
	Day         string
	PhoneNumber string
	TimeSlots   orderedmap.OrderedMap
}

func (o *Order) SendDayWeekMenu(query *tgbotapi.CallbackQuery) error {
	longTermState := &LongTerm{}

	o.cache.Set(fmt.Sprintf("%v_long-term", query.Message.Chat.ID), longTermState)

	var row1 []tgbotapi.InlineKeyboardButton
	var row2 []tgbotapi.InlineKeyboardButton
	var row3 []tgbotapi.InlineKeyboardButton

	row1 = append(row1, tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("Monday", query.Message.From.LanguageCode), "long-day_Monday"))
	row1 = append(row1, tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("Tuesday", query.Message.From.LanguageCode), "long-day_Tuesday"))
	row1 = append(row1, tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("Wednesday", query.Message.From.LanguageCode), "long-day_Wednesday"))

	row2 = append(row2, tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("Thursday", query.Message.From.LanguageCode), "long-day_Thursday"))
	row2 = append(row2, tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("Friday", query.Message.From.LanguageCode), "long-day_Friday"))
	row2 = append(row2, tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("Saturday", query.Message.From.LanguageCode), "long-day_Saturday"))

	row3 = append(row3, tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("Sunday", query.Message.From.LanguageCode), "long-day_Sunday"))

	keyboard := tgbotapi.NewInlineKeyboardMarkup(row1, row2, row3)

	edit := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, o.cfg.GetText("choose_day_week_msg", query.Message.From.LanguageCode))
	edit.ReplyMarkup = &keyboard
	_, err := o.bot.Send(edit)
	return err
}

func (o *Order) SetDay(day string, query *tgbotapi.CallbackQuery) error {
	value, found := o.cache.Get(fmt.Sprintf("%v_long-term", query.Message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	longTermState := value.(*LongTerm)
	longTermState.Day = day
	o.cache.Set(fmt.Sprintf("%v_long-term", query.Message.Chat.ID), longTermState)
	return o.sendTimeSlots(query.Message)
}

func (o *Order) sendTimeSlots(message *tgbotapi.Message) error {
	value, found := o.cache.Get(fmt.Sprintf("%v_complex_id", message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	longTermValue, found := o.cache.Get(fmt.Sprintf("%v_long-term", message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	longTerm := longTermValue.(*LongTerm)
	longTerm.ComplexId = cast.ToString(value)
	longTerm.TimeSlots = *orderedmap.NewOrderedMap()

	timeSlots, err := o.pgStorage.Order().CalculateTimeSlots(
		context.Background(),
		&models.CalculateTimeSlotsRequest{
			ComplexId: cast.ToString(value),
		},
	)
	if err != nil {
		return err
	}

	var row []tgbotapi.InlineKeyboardButton
	var keyboard [][]tgbotapi.InlineKeyboardButton

	for i, slot := range timeSlots.TimeSlots {
		longTerm.TimeSlots.Set(slot, false)
		row = append(row, tgbotapi.NewInlineKeyboardButtonData(
			slot, fmt.Sprintf("long-slot_%v", slot),
		))
		if (i+1)%3 == 0 || i == len(timeSlots.TimeSlots)-1 {
			keyboard = append(keyboard, row)
			row = []tgbotapi.InlineKeyboardButton{}
		}
	}

	o.cache.Set(fmt.Sprintf("%v_long-term", message.Chat.ID), longTerm)

	edit := tgbotapi.NewEditMessageText(message.Chat.ID, message.MessageID, o.cfg.GetText("choose_time_msg", message.From.LanguageCode))
	edit.ReplyMarkup = &tgbotapi.InlineKeyboardMarkup{InlineKeyboard: keyboard}
	_, err = o.bot.Send(edit)
	return err
}

func (o *Order) SetTimeSlot(query *tgbotapi.CallbackQuery, slot string) error {
	extraValue, found := o.cache.Get(fmt.Sprintf("%v_long-term", query.Message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	longTerm := extraValue.(*LongTerm)

	v, _ := longTerm.TimeSlots.Get(slot)
	if cast.ToBool(v) {
		longTerm.TimeSlots.Set(slot, false)
	} else {
		longTerm.TimeSlots.Set(slot, true)
	}
	o.cache.Set(fmt.Sprintf("%v_long-term", query.Message.Chat.ID), longTerm)

	var (
		row      = []tgbotapi.InlineKeyboardButton{}
		keyboard = [][]tgbotapi.InlineKeyboardButton{}
		count    = 0
		flag     = false
	)
	for el := longTerm.TimeSlots.Front(); el != nil; el = el.Next() {
		if cast.ToBool(el.Value) {
			flag = true
			row = append(row, tgbotapi.NewInlineKeyboardButtonData(
				fmt.Sprintf("✅ %v", el.Key), fmt.Sprintf("long-slot_%v", el.Key),
			))
		} else {
			row = append(row, tgbotapi.NewInlineKeyboardButtonData(
				fmt.Sprintf("%v", el.Key), fmt.Sprintf("long-slot_%v", el.Key),
			))
		}
		if (count+1)%3 == 0 || count == longTerm.TimeSlots.Len()-1 {
			keyboard = append(keyboard, row)
			row = []tgbotapi.InlineKeyboardButton{}
		}
		count++
	}

	if flag {
		row = append(row, tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("next_msg", query.From.LanguageCode), "new-long-term"))
		keyboard = append(keyboard, row)
	}

	sendMsg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, o.cfg.GetText("choose_time_msg", query.From.LanguageCode))
	sendMsg.ReplyMarkup = &tgbotapi.InlineKeyboardMarkup{InlineKeyboard: keyboard}
	_, err := o.bot.Send(sendMsg)
	return err
}

func (c *Order) AddLongTerm(query *tgbotapi.CallbackQuery) error {
	extraValue, found := c.cache.Get(fmt.Sprintf("%v_long-term", query.Message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	longTerm := extraValue.(*LongTerm)

	timeSlots := []string{}

	for el := longTerm.TimeSlots.Front(); el != nil; el = el.Next() {
		if cast.ToBool(el.Value) {
			timeSlots = append(timeSlots, cast.ToString(el.Key))
		}
	}

	resp, err := c.pgStorage.Order().CheckTime(
		context.Background(),
		&models.CheckTimeRequest{
			Day:       longTerm.Day,
			ComplexId: longTerm.ComplexId,
			TimeSlots: timeSlots,
		},
	)
	if err != nil {
		return err
	}

	if resp.Exists {
		msg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, c.cfg.GetText("conflict_msg", query.From.LanguageCode))
		_, err := c.bot.Send(msg)
		return err
	}

	sendMsg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, c.cfg.GetText("ask_client_phone_msg", query.From.LanguageCode))
	sendMsg.ParseMode = "HTML"
	_, err = c.bot.Send(sendMsg)
	return err
}

func (o *Order) SetPhoneNumber(message *tgbotapi.Message) error {
	phone := message.Text
	if !util.IsValidPhone(phone) {
		msg := tgbotapi.NewMessage(message.Chat.ID, o.cfg.GetText("wrong_phone_number_msg", message.From.LanguageCode))
		_, err := o.bot.Send(msg)
		return err
	}
	longTerm, found := o.cache.Get(fmt.Sprintf("%v_long-term", message.Chat.ID))
	if !found {
		return errors.New("not found")
	}
	longTermValue := longTerm.(*LongTerm)
	longTermValue.PhoneNumber = phone

	timeSlots := []string{}

	for el := longTermValue.TimeSlots.Front(); el != nil; el = el.Next() {
		if cast.ToBool(el.Value) {
			timeSlots = append(timeSlots, cast.ToString(el.Key))
		}
	}

	_, err := o.pgStorage.LongTerm().Create(
		context.Background(),
		&models.CreateLongTerm{
			OwnerId:     fmt.Sprintf("%v", message.Chat.ID),
			Day:         models.DayOfWeek(longTermValue.Day),
			Time:        timeSlots,
			ComplexId:   longTermValue.ComplexId,
			PhoneNumber: longTermValue.PhoneNumber,
		},
	)
	if err != nil {
		return err
	}

	o.cache.Delete(fmt.Sprintf("%v_complex_id", message.Chat.ID))
	o.cache.Delete(fmt.Sprintf("%v_long-term", message.Chat.ID))

	sendMsg := tgbotapi.NewMessage(message.Chat.ID, o.cfg.GetText("success_long_term", message.From.LanguageCode))
	_, err = o.bot.Send(sendMsg)
	return err
}
