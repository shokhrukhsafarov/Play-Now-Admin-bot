package stadium

import (
	"context"
	"errors"
	"fmt"
	"project/models"

	"github.com/elliotchance/orderedmap"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/spf13/cast"
)

type ExtraLessonState struct {
	ComplexId string
	Day       string
	TimeSlots orderedmap.OrderedMap
}

func (c *Complex) ExtraLesson(query *tgbotapi.CallbackQuery) error {
	c.cache.Delete(fmt.Sprintf("%v_edit", query.Message.Chat.ID))

	extraLessonState := &ExtraLessonState{}

	c.cache.Set(fmt.Sprintf("%v_add-extra", query.Message.Chat.ID), extraLessonState)

	var row1 []tgbotapi.InlineKeyboardButton
	var row2 []tgbotapi.InlineKeyboardButton
	var row3 []tgbotapi.InlineKeyboardButton

	row1 = append(row1, tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("Monday", query.From.LanguageCode), "day_Monday"))
	row1 = append(row1, tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("Tuesday", query.From.LanguageCode), "day_Tuesday"))
	row1 = append(row1, tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("Wednesday", query.From.LanguageCode), "day_Wednesday"))

	row2 = append(row2, tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("Thursday", query.From.LanguageCode), "day_Thursday"))
	row2 = append(row2, tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("Friday", query.From.LanguageCode), "day_Friday"))
	row2 = append(row2, tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("Saturday", query.From.LanguageCode), "day_Saturday"))

	row3 = append(row3, tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("Sunday", query.From.LanguageCode), "day_Sunday"))

	keyboard := tgbotapi.NewInlineKeyboardMarkup(row1, row2, row3)

	edit := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, c.cfg.GetText("choose_day_week_msg", query.From.LanguageCode))
	edit.ReplyMarkup = &keyboard
	_, err := c.bot.Send(edit)
	return err
}

func (c *Complex) SetDay(day string, query *tgbotapi.CallbackQuery) error {
	value, found := c.cache.Get(fmt.Sprintf("%v_add-extra", query.Message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	extraLessonState := value.(*ExtraLessonState)
	extraLessonState.Day = day
	c.cache.Set(fmt.Sprintf("%v_add-extra", query.Message.Chat.ID), extraLessonState)
	return c.sendTimeSlots(query.Message, query)
}

func (c *Complex) sendTimeSlots(message *tgbotapi.Message, query *tgbotapi.CallbackQuery) error {
	value, found := c.cache.Get(fmt.Sprintf("%v_complex_id", message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	extraValue, found := c.cache.Get(fmt.Sprintf("%v_add-extra", message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	extraLesson := extraValue.(*ExtraLessonState)
	extraLesson.ComplexId = cast.ToString(value)
	extraLesson.TimeSlots = *orderedmap.NewOrderedMap()

	timeSlots, err := c.pgStore.Order().CalculateTimeSlots(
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
		extraLesson.TimeSlots.Set(slot, false)
		row = append(row, tgbotapi.NewInlineKeyboardButtonData(
			slot, fmt.Sprintf("extra-slot_%v", slot),
		))
		if (i+1)%3 == 0 || i == len(timeSlots.TimeSlots)-1 {
			keyboard = append(keyboard, row)
			row = []tgbotapi.InlineKeyboardButton{}
		}
	}

	c.cache.Set(fmt.Sprintf("%v_add-extra", message.Chat.ID), extraLesson)

	edit := tgbotapi.NewEditMessageText(message.Chat.ID, message.MessageID, c.cfg.GetText("choose_time_msg", query.From.LanguageCode))
	edit.ReplyMarkup = &tgbotapi.InlineKeyboardMarkup{InlineKeyboard: keyboard}
	_, err = c.bot.Send(edit)
	return err
}

func (c *Complex) SetTimeSlot(query *tgbotapi.CallbackQuery, slot string) error {
	extraValue, found := c.cache.Get(fmt.Sprintf("%v_add-extra", query.Message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	extraLesson := extraValue.(*ExtraLessonState)

	v, _ := extraLesson.TimeSlots.Get(slot)
	if cast.ToBool(v) {
		extraLesson.TimeSlots.Set(slot, false)
	} else {
		extraLesson.TimeSlots.Set(slot, true)
	}
	c.cache.Set(fmt.Sprintf("%v_add-extra", query.Message.Chat.ID), extraLesson)

	var (
		row      = []tgbotapi.InlineKeyboardButton{}
		keyboard = [][]tgbotapi.InlineKeyboardButton{}
		count    = 0
		flag     = false
	)
	for el := extraLesson.TimeSlots.Front(); el != nil; el = el.Next() {
		if cast.ToBool(el.Value) {
			flag = true
			row = append(row, tgbotapi.NewInlineKeyboardButtonData(
				fmt.Sprintf("✅ %v", el.Key), fmt.Sprintf("extra-slot_%v", el.Key),
			))
		} else {
			row = append(row, tgbotapi.NewInlineKeyboardButtonData(
				fmt.Sprintf("%v", el.Key), fmt.Sprintf("extra-slot_%v", el.Key),
			))
		}
		if (count+1)%3 == 0 || count == extraLesson.TimeSlots.Len()-1 {
			keyboard = append(keyboard, row)
			row = []tgbotapi.InlineKeyboardButton{}
		}
		count++
	}

	if flag {
		row = append(row, tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("next_msg", query.From.LanguageCode), "new-extra-lesson"))
		keyboard = append(keyboard, row)
	}

	sendMsg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, c.cfg.GetText("choose_time_msg", query.From.LanguageCode))
	sendMsg.ReplyMarkup = &tgbotapi.InlineKeyboardMarkup{InlineKeyboard: keyboard}
	_, err := c.bot.Send(sendMsg)
	return err
}

func (c *Complex) AddExtraLesson(query *tgbotapi.CallbackQuery) error {
	extraValue, found := c.cache.Get(fmt.Sprintf("%v_add-extra", query.Message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	extraLesson := extraValue.(*ExtraLessonState)

	timeSlots := []string{}

	for el := extraLesson.TimeSlots.Front(); el != nil; el = el.Next() {
		if cast.ToBool(el.Value) {
			timeSlots = append(timeSlots, cast.ToString(el.Key))
		}
	}

	resp, err := c.pgStore.Order().CheckTime(
		context.Background(),
		&models.CheckTimeRequest{
			Day:       extraLesson.Day,
			ComplexId: extraLesson.ComplexId,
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

	_, err = c.pgStore.ExtraLesson().Create(
		context.Background(),
		&models.CreateExtraLesson{
			OwnerId:   fmt.Sprintf("%v", query.Message.Chat.ID),
			Day:       models.DayOfWeek(extraLesson.Day),
			Time:      timeSlots,
			ComplexId: extraLesson.ComplexId,
		},
	)
	if err != nil {
		return err
	}

	c.cache.Delete(fmt.Sprintf("%v_complex_id", query.Message.Chat.ID))
	c.cache.Delete(fmt.Sprintf("%v_add-extra", query.Message.Chat.ID))

	sendMsg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, c.cfg.GetText("extra_lesson_added_msg", query.From.LanguageCode))
	_, err = c.bot.Send(sendMsg)
	return err
}
