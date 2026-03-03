package request

import (
	"context"
	"fmt"
	"project/models"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (r *Request) GetListHistoryRequest(message *tgbotapi.Message) error {
	orders, err := r.pgStorage.Order().GetList(
		context.Background(),
		&models.GetListOrderRequest{
			IsHistoryRequest: true,
			OwnerId:          fmt.Sprintf("%v", message.From.ID),
			Limit:            10,
		},
	)
	if err != nil {
		return err
	}

	if len(orders.Orders) == 0 {
		msg := tgbotapi.NewMessage(message.Chat.ID, r.cfg.GetText("empty_history_requests_msg", message.From.LanguageCode))
		_, err = r.bot.Send(msg)
		return err
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, r.cfg.GetText("last_ten_orders_msg", message.From.LanguageCode))
	_, err = r.bot.Send(msg)
	if err != nil {
		return err
	}
	for _, order := range orders.Orders {
		var (
			method string
			status string
		)

		if order.PaymentMethod == "cash" {
			method = r.cfg.GetText("cash_msg", message.From.LanguageCode)
		} else {
			method = r.cfg.GetText("plastic_card_msg", message.From.LanguageCode)
		}

		if order.Status == "cancelled" {
			status = "❌"
		} else {
			status = "✅"
		}

		timeSlots := strings.Join(order.Time, ", ")

		msg := fmt.Sprintf(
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

		if order.IsAdmin {
			msg += fmt.Sprintf("\n\n%v", r.cfg.GetText("extra_info_msg", message.From.LanguageCode))
		} else {
			msg += fmt.Sprintf("\n\n%v: %v", r.cfg.GetText("status_msg", message.From.LanguageCode), status)
			if order.Status == "cancelled" {
				msg += fmt.Sprintf("\n%v: %v", r.cfg.GetText("reason_msg", message.From.LanguageCode), order.Reason)
			}
		}

		sendMsg := tgbotapi.NewMessage(message.Chat.ID, msg)
		sendMsg.ParseMode = "HTML"
		_, err := r.bot.Send(sendMsg)
		if err != nil {
			return err
		}
	}

	return nil
}
