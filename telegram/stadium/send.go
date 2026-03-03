package stadium

import (
	"context"
	"project/models"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (c *Complex) sendStadiumNameMsg(message *tgbotapi.Message) error {
	var (
		stadiumNameMsg = c.cfg.GetText("ask_stadium_name_msg", message.From.LanguageCode)
	)
	msg := tgbotapi.NewMessage(message.Chat.ID, stadiumNameMsg)
	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(c.cfg.GetText("back_btn", message.From.LanguageCode)),
		),
	)
	_, err := c.bot.Send(msg)
	return err
}

func (c *Complex) sendCategoryMsg(message *tgbotapi.Message) error {
	categories, err := c.pgStore.Category().GetList(
		context.Background(),
		&models.GetListCategoryRequest{},
	)
	if err != nil {
		return err
	}

	numRows := (categories.Count + 1) / 2
	replyKeyboard := tgbotapi.NewReplyKeyboard()
	for i := 0; i < numRows; i++ {
		startIndex := i * 2
		endIndex := startIndex + 2
		if endIndex > categories.Count {
			endIndex = categories.Count
		}
		rowButtons := categories.Categories[startIndex:endIndex]
		row := tgbotapi.NewKeyboardButtonRow()
		for _, category := range rowButtons {
			if message.From.LanguageCode == "uz" {
				row = append(row, tgbotapi.NewKeyboardButton(category.NameUz))
			} else {
				row = append(row, tgbotapi.NewKeyboardButton(category.NameRu))
			}
		}

		replyKeyboard.Keyboard = append(replyKeyboard.Keyboard, row)
	}
	replyKeyboard.Keyboard = append(replyKeyboard.Keyboard, tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton(c.cfg.GetText("back_btn", message.From.LanguageCode)),
	))

	var (
		categoryMsg = c.cfg.GetText("select_category_msg", message.From.LanguageCode)
	)
	msg := tgbotapi.NewMessage(message.Chat.ID, categoryMsg)
	msg.ReplyMarkup = replyKeyboard

	_, err = c.bot.Send(msg)
	return err
}

func (c *Complex) sendRegionMsg(message *tgbotapi.Message) error {
	regions, err := c.pgStore.Region().GetList(
		context.Background(),
		&models.GetListRegionRequest{},
	)
	if err != nil {
		return err
	}

	numRows := (regions.Count + 1) / 2
	replyKeyboard := tgbotapi.NewReplyKeyboard()
	for i := 0; i < numRows; i++ {
		startIndex := i * 2
		endIndex := startIndex + 2
		if endIndex > regions.Count {
			endIndex = regions.Count
		}
		rowButtons := regions.Regions[startIndex:endIndex]
		row := tgbotapi.NewKeyboardButtonRow()
		for _, region := range rowButtons {
			if message.From.LanguageCode == "uz" {
				row = append(row, tgbotapi.NewKeyboardButton(region.NameUz))
			} else {
				row = append(row, tgbotapi.NewKeyboardButton(region.NameRu))
			}
		}
		replyKeyboard.Keyboard = append(replyKeyboard.Keyboard, row)
	}
	replyKeyboard.Keyboard = append(replyKeyboard.Keyboard, tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton(c.cfg.GetText("back_btn", message.From.LanguageCode)),
	))

	var (
		regionMsg = c.cfg.GetText("select_region_msg", message.From.LanguageCode)
	)
	msg := tgbotapi.NewMessage(message.Chat.ID, regionMsg)
	msg.ReplyMarkup = replyKeyboard

	_, err = c.bot.Send(msg)
	return err
}

func (c *Complex) sendPriceMsg(message *tgbotapi.Message) error {
	var (
		priceMsg = c.cfg.GetText("ask_price_msg", message.From.LanguageCode)
	)
	msg := tgbotapi.NewMessage(message.Chat.ID, priceMsg)
	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(c.cfg.GetText("back_btn", message.From.LanguageCode)),
		),
	)
	msg.ParseMode = "HTML"
	_, err := c.bot.Send(msg)
	return err
}

func (c *Complex) sendAddressMsg(message *tgbotapi.Message) error {
	var (
		addressMsg = c.cfg.GetText("ask_address_msg", message.From.LanguageCode)
	)
	msg := tgbotapi.NewMessage(message.Chat.ID, addressMsg)
	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(c.cfg.GetText("back_btn", message.From.LanguageCode)),
		),
	)
	_, err := c.bot.Send(msg)
	return err
}

func (c *Complex) sendLocationMsg(message *tgbotapi.Message) error {
	var (
		locationMsg = c.cfg.GetText("ask_location_msg", message.From.LanguageCode)
	)
	msg := tgbotapi.NewMessage(message.Chat.ID, locationMsg)
	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButtonLocation(c.cfg.GetText("send_location_btn", message.From.LanguageCode)),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(c.cfg.GetText("back_btn", message.From.LanguageCode)),
		),
	)
	_, err := c.bot.Send(msg)
	return err
}

func (c *Complex) sendDescriptionMsg(message *tgbotapi.Message) error {
	var (
		descriptionMsg = c.cfg.GetText("ask_description_msg", message.From.LanguageCode)
	)
	msg := tgbotapi.NewMessage(message.Chat.ID, descriptionMsg)
	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(c.cfg.GetText("back_btn", message.From.LanguageCode)),
		),
	)
	_, err := c.bot.Send(msg)
	return err
}

func (c *Complex) sendWorkHourMsg(message *tgbotapi.Message) error {
	var (
		workHourMsg = c.cfg.GetText("ask_work_hour_msg", message.From.LanguageCode)
	)
	msg := tgbotapi.NewMessage(message.Chat.ID, workHourMsg)
	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(c.cfg.GetText("back_btn", message.From.LanguageCode)),
		),
	)
	msg.ParseMode = "HTML"

	_, err := c.bot.Send(msg)
	return err
}

func (c *Complex) sendCardNumberMsg(message *tgbotapi.Message) error {
	var (
		cardNumberMsg = c.cfg.GetText("ask_card_number_msg", message.From.LanguageCode)
	)
	msg := tgbotapi.NewMessage(message.Chat.ID, cardNumberMsg)
	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(c.cfg.GetText("back_btn", message.From.LanguageCode)),
		),
	)
	_, err := c.bot.Send(msg)
	return err
}

func (c *Complex) sendPhoneNumberMsg(message *tgbotapi.Message) error {
	var (
		phoneNumberMsg = c.cfg.GetText("ask_phone_number_msg", message.From.LanguageCode)
	)
	msg := tgbotapi.NewMessage(message.Chat.ID, phoneNumberMsg)
	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(c.cfg.GetText("back_btn", message.From.LanguageCode)),
		),
	)
	msg.ParseMode = "HTML"

	_, err := c.bot.Send(msg)
	return err
}

func (c *Complex) sendPictureMsg(message *tgbotapi.Message) error {
	askPictureMsg := c.cfg.GetText("ask_picture_msg", message.From.LanguageCode)
	msg := tgbotapi.NewMessage(message.Chat.ID, askPictureMsg)
	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(c.cfg.GetText("back_btn", message.From.LanguageCode)),
		),
	)
	msg.ParseMode = "HTML"
	_, err := c.bot.Send(msg)
	return err
}
