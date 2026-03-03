package request

import (
	"context"
	"fmt"
	"project/models"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (r *Request) GetListActiveRequest(message *tgbotapi.Message) error {
	orders, err := r.pgStorage.Order().GetList(
		context.Background(),
		&models.GetListOrderRequest{
			OwnerId: fmt.Sprintf("%v", message.From.ID),
		},
	)
	if err != nil {
		return err
	}

	if len(orders.Orders) == 0 {
		msg := tgbotapi.NewMessage(message.Chat.ID, r.cfg.GetText("empty_requests_msg", message.From.LanguageCode))
		_, err = r.bot.Send(msg)
		return err
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, r.cfg.GetText("your_active_request_mgs", message.From.LanguageCode))
	_, err = r.bot.Send(msg)
	if err != nil {
		return err
	}

	msgIds := []int{}

	for _, order := range orders.Orders {
		var method string
		if order.PaymentMethod == "cash" {
			method = r.cfg.GetText("cash_msg", message.From.LanguageCode)
		} else {
			method = r.cfg.GetText("plastic_card_msg", message.From.LanguageCode)
		}

		timeSlots := strings.Join(order.Time, ", ")

		text := fmt.Sprintf(
			"%v: %v\n%v: %v\n\n%v: %v\n%v: %v\n\n%v: %v\n%v: %v\n%v: %v",
			r.cfg.GetText("stadium_name_msg", message.From.LanguageCode),
			order.ComplexName,
			r.cfg.GetText("stadium_address_msg", message.From.LanguageCode),
			order.ComplexAddress,
			r.cfg.GetText("date_msg", message.From.LanguageCode),
			order.Date,
			r.cfg.GetText("time_msg", message.From.LanguageCode),
			timeSlots,
			r.cfg.GetText("price_msg", message.From.LanguageCode),
			order.Price,
			r.cfg.GetText("payment_method_msg", message.From.LanguageCode),
			method,
			r.cfg.GetText("client_phone_number_msg", message.From.LanguageCode),
			order.PhoneNumber,
		)

		// inline buttons
		inlineKeyboard := tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData(r.cfg.GetText("accept_request_btn", message.From.LanguageCode), fmt.Sprintf("accept-request_%v", order.Id)),
				tgbotapi.NewInlineKeyboardButtonData(r.cfg.GetText("reject_request_btn", message.From.LanguageCode), fmt.Sprintf("cancel-request_%v", order.Id)),
			),
		)

		if order.PaymentMethod == "cash" {
			msg := tgbotapi.NewMessage(message.Chat.ID, text)
			msg.ReplyMarkup = inlineKeyboard
			msg.ParseMode = "HTML"
			sentMsg, err := r.bot.Send(msg)
			if err != nil {
				return err
			}
			msgIds = append(msgIds, sentMsg.MessageID)
			continue
		}

		photoConfig := tgbotapi.NewPhoto(message.Chat.ID, tgbotapi.FileURL(order.PaymentImg))
		photoConfig.Caption = text
		photoConfig.ReplyMarkup = inlineKeyboard
		photoConfig.ParseMode = "HTML"
		sentMsg, err := r.bot.Send(photoConfig)
		if err != nil {
			return err
		}
		msgIds = append(msgIds, sentMsg.MessageID)
	}

	r.cache.Set(fmt.Sprintf("%v_ids", message.Chat.ID), msgIds)

	return nil
}
