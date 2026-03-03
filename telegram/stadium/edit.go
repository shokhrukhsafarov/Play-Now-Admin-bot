package stadium

import (
	"context"
	"errors"
	"fmt"
	"project/models"
	"project/util"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/spf13/cast"
)

func (c *Complex) EditMenu(complexId string, query *tgbotapi.CallbackQuery) error {
	cacheValue, found := c.cache.Get(fmt.Sprintf("%v_listIds", query.Message.Chat.ID))
	if found {
		c.cache.Delete(fmt.Sprintf("%v_listIds", query.Message.Chat.ID))
		msgIds := cast.ToIntSlice(cacheValue)
		c.deleteMsgs(query.Message.Chat.ID, msgIds)
	}

	c.cache.Set(fmt.Sprintf("%v_complex_id", query.Message.Chat.ID), complexId)

	msg := tgbotapi.NewMessage(query.Message.Chat.ID, c.cfg.GetText("choose_edit_msg", query.From.LanguageCode))
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("edit_name_msg", query.From.LanguageCode), "edit-name"),
			tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("edit_price_msg", query.From.LanguageCode), "edit-price"),
			tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("edit_time_msg", query.From.LanguageCode), "edit-time"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("edit_phone_msg", query.From.LanguageCode), "edit-phone"),
			tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("edit_card_msg", query.From.LanguageCode), "edit-card"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("add_extra_lesson_msg", query.From.LanguageCode), "add-extra-lesson"),
		),
	)
	_, err := c.bot.Send(msg)
	return err
}

func (c *Complex) deleteMsgs(chatId int64, msgIds []int) {
	for _, v := range msgIds {
		deleteMsg := tgbotapi.NewDeleteMessage(chatId, v)
		c.bot.Send(deleteMsg)
	}
}

func (c *Complex) EditName(query *tgbotapi.CallbackQuery) error {
	c.cache.Set(fmt.Sprintf("%v_edit", query.Message.Chat.ID), "name")

	msg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, c.cfg.GetText("new_name_msg", query.From.LanguageCode))
	_, err := c.bot.Send(msg)
	return err
}

func (c *Complex) EditPrice(query *tgbotapi.CallbackQuery) error {
	c.cache.Set(fmt.Sprintf("%v_edit", query.Message.Chat.ID), "cost")

	msg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, c.cfg.GetText("new_cost_msg", query.From.LanguageCode))
	_, err := c.bot.Send(msg)
	return err
}

func (c *Complex) EditTime(query *tgbotapi.CallbackQuery) error {
	c.cache.Set(fmt.Sprintf("%v_edit", query.Message.Chat.ID), "time")

	msg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, c.cfg.GetText("new_time_msg", query.From.LanguageCode))
	_, err := c.bot.Send(msg)
	return err
}

func (c *Complex) EditPhone(query *tgbotapi.CallbackQuery) error {
	c.cache.Set(fmt.Sprintf("%v_edit", query.Message.Chat.ID), "phone_number")

	msg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, c.cfg.GetText("new_phone_msg", query.From.LanguageCode))
	_, err := c.bot.Send(msg)
	return err
}

func (c *Complex) EditCard(query *tgbotapi.CallbackQuery) error {
	c.cache.Set(fmt.Sprintf("%v_edit", query.Message.Chat.ID), "plastic_card")

	msg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, c.cfg.GetText("new_card_msg", query.From.LanguageCode))
	_, err := c.bot.Send(msg)
	return err
}

func (c *Complex) DeleteComplex(query *tgbotapi.CallbackQuery) error {
	value, found := c.cache.Get(fmt.Sprintf("%v_complex_id", query.Message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	complexId := cast.ToString(value)

	_, err := c.pgStore.Complex().Delete(
		context.Background(),
		&models.ComplexPrimaryKey{
			Id: complexId,
		},
	)
	if err != nil {
		return err
	}

	msg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, c.cfg.GetText("success_delete_msg", query.From.LanguageCode))
	_, err = c.bot.Send(msg)
	if err != nil {
		return err
	}

	c.cache.Delete(fmt.Sprintf("%v_complex_id", query.Message.Chat.ID))
	return nil
}

func (c *Complex) EditHandler(message *tgbotapi.Message) error {
	editValue, found := c.cache.Get(fmt.Sprintf("%v_edit", message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	complexValue, found := c.cache.Get(fmt.Sprintf("%v_complex_id", message.Chat.ID))
	if !found {
		return errors.New("not found")
	}

	fields := map[string]interface{}{}

	state := cast.ToString(editValue)
	if state == "cost" {
		if !util.IsNumber(message.Text) {
			sendMsg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("wrong_price_msg", message.From.LanguageCode))
			sendMsg.ParseMode = tgbotapi.ModeHTML
			_, err := c.bot.Send(sendMsg)
			return err
		}
	} else if state == "plastic_card" {
		if !util.IsCardNumber(message.Text) {
			sendMsg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("wrong_card_number_msg", message.From.LanguageCode))
			sendMsg.ParseMode = tgbotapi.ModeHTML
			_, err := c.bot.Send(sendMsg)
			return err
		}
	} else if state == "phone_number" {
		if !util.IsValidPhone(message.Text) {
			sendMsg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("wrong_phone_number_msg", message.From.LanguageCode))
			sendMsg.ParseMode = tgbotapi.ModeHTML
			_, err := c.bot.Send(sendMsg)
			return err
		}
	} else if state == "time" {
		timStr, valid := util.IsValidTimeRange(message.Text)
		if !valid {
			sendMsg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("wrong_work_hour_msg", message.From.LanguageCode))
			sendMsg.ParseMode = tgbotapi.ModeHTML
			_, err := c.bot.Send(sendMsg)
			return err
		}
		parts := strings.Split(timStr, "-")
		fromTime := parts[0]
		toTime := parts[1]

		layout := "15:04"
		startTime, _ := time.Parse(layout, fromTime)
		endTime, _ := time.Parse(layout, toTime)
		if !startTime.Before(endTime) {
			sendMsg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("wrong_work_hour_msg", message.From.LanguageCode))
			sendMsg.ParseMode = tgbotapi.ModeHTML
			_, err := c.bot.Send(sendMsg)
			return err
		}

		fields["from_time"] = fromTime
		fields["to_time"] = toTime
		_, err := c.pgStore.Complex().UpdatePatch(
			context.Background(),
			&models.UpdatePatchRequest{
				Id:     cast.ToString(complexValue),
				Fields: fields,
			},
		)
		if err != nil {
			return err
		}
		c.cache.Delete(fmt.Sprintf("%v_complex_id", message.Chat.ID))
		c.cache.Delete(fmt.Sprintf("%v_edit", message.Chat.ID))

		msg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("update_success_msg", message.From.LanguageCode))
		_, err = c.bot.Send(msg)
		return err
	}

	fields[state] = message.Text
	_, err := c.pgStore.Complex().UpdatePatch(
		context.Background(),
		&models.UpdatePatchRequest{
			Id:     cast.ToString(complexValue),
			Fields: fields,
		},
	)
	if err != nil {
		return err
	}

	c.cache.Delete(fmt.Sprintf("%v_complex_id", message.Chat.ID))
	c.cache.Delete(fmt.Sprintf("%v_edit", message.Chat.ID))

	msg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("update_success_msg", message.From.LanguageCode))
	_, err = c.bot.Send(msg)
	return err
}
