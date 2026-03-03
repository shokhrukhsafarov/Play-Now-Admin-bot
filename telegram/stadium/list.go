package stadium

import (
	"context"
	"fmt"
	"project/models"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (c *Complex) ListStadium(message *tgbotapi.Message) error {
	stadiums, err := c.pgStore.Complex().GetList(
		context.Background(),
		&models.GetListComplexRequest{
			OwnerId: fmt.Sprintf("%v", message.Chat.ID),
		},
	)
	if err != nil {
		return err
	}

	if stadiums.Count == 0 {
		msg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("empty_stadium_msg", message.From.LanguageCode))
		_, err := c.bot.Send(msg)
		return err
	}

	msgIds := []int{}

	for _, stadium := range stadiums.Complexes {
		text := fmt.Sprintf(
			"%v: %v\n%v: %v\n%v: %v\n%v: %v-%v\n%v: %v\n%v: %v",
			c.cfg.GetText("stadium_name_msg", message.From.LanguageCode),
			stadium.Name,
			c.cfg.GetText("stadium_address_msg", message.From.LanguageCode),
			stadium.Address,
			c.cfg.GetText("price_msg", message.From.LanguageCode),
			stadium.Cost,
			c.cfg.GetText("working_time_msg", message.From.LanguageCode),
			stadium.FromTime,
			stadium.ToTime,
			c.cfg.GetText("phone_number_msg", message.From.LanguageCode),
			stadium.PhoneNumber,
			c.cfg.GetText("card_msg", message.From.LanguageCode),
			stadium.PlasticCard,
		)

		inlineKeyboard := tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("edit_btn", message.From.LanguageCode), fmt.Sprintf("edit_%v", stadium.Id)),
				tgbotapi.NewInlineKeyboardButtonData(c.cfg.GetText("make_order_btn", message.From.LanguageCode), fmt.Sprintf("reserve_%v", stadium.Id)),
			),
		)

		msg := tgbotapi.NewMessage(message.Chat.ID, text)
		msg.ReplyMarkup = inlineKeyboard
		msg.ParseMode = "HTML"
		sentMsg, err := c.bot.Send(msg)
		if err != nil {
			return err
		}
		msgIds = append(msgIds, sentMsg.MessageID)
	}

	c.cache.Set(fmt.Sprintf("%v_listIds", message.Chat.ID), msgIds)

	return nil
}
