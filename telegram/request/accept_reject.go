package request

import (
	"context"
	"errors"
	"fmt"
	"log"
	"project/models"
	"project/telegram/common"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/spf13/cast"
)

func (r *Request) AcceptRequest(id string, query *tgbotapi.CallbackQuery) error {
	fields := map[string]interface{}{
		"status": "accepted",
	}

	_, err := r.pgStorage.Order().UpdatePatch(
		context.Background(),
		&models.UpdatePatchRequest{
			Id:     id,
			Fields: fields,
		},
	)
	if err != nil {
		return err
	}

	order, err := r.pgStorage.Order().GetById(
		context.Background(),
		&models.OrderPrimaryKey{Id: id},
	)
	if err != nil {
		return err
	}

	err = r.sendToClientMsg(order)
	if err != nil {
		log.Println("Error sending to client->", err)
	}

	var (
		chatId       = query.Message.Chat.ID
		messageId    = query.Message.MessageID
		languageCode = fmt.Sprintf("%v", query.From.LanguageCode)
	)

	if query.Message.Text != "" {
		msg := fmt.Sprintf("%v\n\n%v", query.Message.Text, r.cfg.GetText("request_accepted_msg", languageCode))
		editMessage := tgbotapi.NewEditMessageText(chatId, messageId, msg)
		_, err = r.bot.Send(editMessage)
		return err
	}

	msg := fmt.Sprintf("%v\n\n%v", query.Message.Caption, r.cfg.GetText("request_accepted_msg", languageCode))
	editMessage := tgbotapi.NewEditMessageCaption(chatId, messageId, msg)
	_, err = r.bot.Send(editMessage)
	return err
}

func (r *Request) AskWhyCancel(id string, query *tgbotapi.CallbackQuery) error {
	cacheValue, found := r.cache.Get(fmt.Sprintf("%v_ids", query.Message.Chat.ID))
	if found {
		r.cache.Delete(fmt.Sprintf("%v_ids", query.Message.Chat.ID))
		msgIds := cast.ToIntSlice(cacheValue)
		r.deleteMsgs(query.Message.Chat.ID, msgIds)
	}

	var value interface{} = map[string]string{
		"id":   id,
		"text": query.Message.Text,
	}
	r.cache.Set(fmt.Sprintf("%v_cancel", query.Message.Chat.ID), value)

	msg := tgbotapi.NewMessage(query.Message.Chat.ID, r.cfg.GetText("ask_why_cancel_msg", query.From.LanguageCode))
	msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
	_, err := r.bot.Send(msg)
	return err
}

func (r *Request) CancelRequest(message *tgbotapi.Message) error {
	value, found := r.cache.Get(fmt.Sprintf("%v_cancel", message.Chat.ID))
	if !found {
		msg := tgbotapi.NewMessage(message.Chat.ID, r.cfg.GetText("system_error_msg", message.From.LanguageCode))
		r.bot.Send(msg)
		return errors.New("cache not found inside cancel request")
	}

	r.cache.Delete(fmt.Sprintf("%v_cancel", message.Chat.ID))

	cacheValue := cast.ToStringMapString(value)

	fields := map[string]interface{}{
		"status": "cancelled",
		"reason": message.Text,
	}

	_, err := r.pgStorage.Order().UpdatePatch(
		context.Background(),
		&models.UpdatePatchRequest{
			Id:     cacheValue["id"],
			Fields: fields,
		},
	)
	if err != nil {
		return err
	}

	order, err := r.pgStorage.Order().GetById(
		context.Background(),
		&models.OrderPrimaryKey{Id: cacheValue["id"]},
	)
	if err != nil {
		return err
	}

	err = r.sendToClientMsg(order)
	if err != nil {
		log.Println("Error sending to client->", err)
	}

	var (
		chatId       = message.Chat.ID
		languageCode = fmt.Sprintf("%v", message.From.LanguageCode)
	)

	msg := fmt.Sprintf("%v\n\n%v", cacheValue["text"], r.cfg.GetText("request_canceled_msg", languageCode))
	sendMsg := tgbotapi.NewMessage(chatId, msg)
	sendMsg.ParseMode = "HTML"
	_, err = r.bot.Send(sendMsg)
	if err != nil {
		return err
	}
	return common.SendMainMenu(r.bot, message, r.cfg)
}

func (r *Request) deleteMsgs(chatId int64, msgIds []int) {
	for _, v := range msgIds {
		deleteMsg := tgbotapi.NewDeleteMessage(chatId, v)
		r.bot.Send(deleteMsg)
	}
}

func (r *Request) sendToClientMsg(order *models.Order) error {
	bot, err := tgbotapi.NewBotAPI("6264207337:AAGtODI34aDa_I4E2m9Yoxibxi183N5uCXQ")
	if err != nil {
		return err
	}

	clientTelegramIdInt, err := strconv.Atoi(order.ClientTelegramId)
	if err != nil {
		return err
	}

	var (
		status string
		method string
	)
	if order.Status == "accepted" {
		status = fmt.Sprintf("%v\n\n", r.cfg.GetText("accepted_request_msg", order.ClientLanguageCode))
	} else {
		status = fmt.Sprintf(
			"%v\n\n%v: %v\n\n",
			r.cfg.GetText("rejected_request_msg", order.ClientLanguageCode),
			r.cfg.GetText("reason_msg", order.ClientLanguageCode),
			order.Reason,
		)
	}

	if order.PaymentMethod == "cash" {
		method = r.cfg.GetText("cash_msg", order.ClientLanguageCode)
	} else {
		method = r.cfg.GetText("plastic_card_msg", order.ClientLanguageCode)
	}

	timeSlots := strings.Join(order.Time, ", ")

	msg := fmt.Sprintf(
		"%v%v: %v\n%v: %v\n\n%v: %v\n%v: %v\n\n%v: %v\n%v: %v\n%v: %v",
		status,
		r.cfg.GetText("stadium_name_msg", order.ClientLanguageCode),
		order.ComplexName,
		r.cfg.GetText("stadium_address_msg", order.ClientLanguageCode),
		order.ComplexAddress,
		r.cfg.GetText("date_msg", order.ClientLanguageCode),
		order.Date,
		r.cfg.GetText("time_msg", order.ClientLanguageCode),
		timeSlots,
		r.cfg.GetText("price_msg", order.ClientLanguageCode),
		order.Price,
		r.cfg.GetText("payment_method_msg", order.ClientLanguageCode),
		method,
		r.cfg.GetText("owner_phone_number_msg", order.ClientLanguageCode),
		order.OwnerPhoneNumber,
	)

	sendMsg := tgbotapi.NewMessage(int64(clientTelegramIdInt), msg)
	sendMsg.ParseMode = "HTML"
	_, err = bot.Send(sendMsg)
	return err
}
