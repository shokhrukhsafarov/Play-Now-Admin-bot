package stadium

import (
	"context"
	"fmt"
	"project/models"
	"project/telegram/common"
	"project/util"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (c *Complex) setStadiumName(message *tgbotapi.Message, complexState *ComplexState) error {
	name := message.Text
	if len(name) > 50 {
		msg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("exceed_complex_name_limit_msg", message.From.LanguageCode))
		_, err := c.bot.Send(msg)
		return err
	}
	complexState.Name = name
	c.cache.Set(fmt.Sprintf("%v_complex", message.Chat.ID), complexState)

	return c.checkState(message)
}

func (c *Complex) setCategory(message *tgbotapi.Message, complexState *ComplexState) error {
	categories, err := c.pgStore.Category().GetList(
		context.Background(),
		&models.GetListCategoryRequest{},
	)
	if err != nil {
		return err
	}

	for _, category := range categories.Categories {
		if category.NameRu == message.Text || category.NameUz == message.Text {
			complexState.CategoryId = category.Id
			c.cache.Set(fmt.Sprintf("%v_complex", message.Chat.ID), complexState)

			return c.checkState(message)
		}
	}

	sendMsg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("wrong_category_msg", message.From.LanguageCode))
	sendMsg.ParseMode = tgbotapi.ModeHTML
	_, err = c.bot.Send(sendMsg)
	return err
}

func (c *Complex) setRegion(message *tgbotapi.Message, complexState *ComplexState) error {
	regions, err := c.pgStore.Region().GetList(
		context.Background(),
		&models.GetListRegionRequest{},
	)
	if err != nil {
		return err
	}

	for _, region := range regions.Regions {
		if region.NameRu == message.Text || region.NameUz == message.Text {
			complexState.RegionId = region.Id
			c.cache.Set(fmt.Sprintf("%v_complex", message.Chat.ID), complexState)

			return c.checkState(message)
		}
	}

	sendMsg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("wrong_region_msg", message.From.LanguageCode))
	sendMsg.ParseMode = tgbotapi.ModeHTML
	_, err = c.bot.Send(sendMsg)
	return err
}

func (c *Complex) setPrice(message *tgbotapi.Message, complexState *ComplexState) error {
	if len(complexState.Pictures) == 0 {
		msg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("wrong_picture_msg", message.From.LanguageCode))
		_, err := c.bot.Send(msg)
		return err
	}
	price := message.Text
	if !util.IsNumber(price) {
		sendMsg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("wrong_price_msg", message.From.LanguageCode))
		sendMsg.ParseMode = tgbotapi.ModeHTML
		_, err := c.bot.Send(sendMsg)
		return err
	}

	priceInt, _ := strconv.Atoi(price)
	complexState.Price = priceInt
	c.cache.Set(fmt.Sprintf("%v_complex", message.Chat.ID), complexState)

	return c.checkState(message)
}

func (c *Complex) setAddress(message *tgbotapi.Message, complexState *ComplexState) error {
	address := message.Text
	complexState.Address = address
	c.cache.Set(fmt.Sprintf("%v_complex", message.Chat.ID), complexState)

	return c.checkState(message)
}

func (c *Complex) setLocation(message *tgbotapi.Message, complexState *ComplexState) error {
	if message.Location == nil {
		sendMsg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("wrong_location_msg", message.From.LanguageCode))
		sendMsg.ParseMode = tgbotapi.ModeHTML
		_, err := c.bot.Send(sendMsg)
		return err
	}
	location := message.Location
	complexState.Lat = location.Latitude
	complexState.Lng = location.Longitude
	c.cache.Set(fmt.Sprintf("%v_complex", message.Chat.ID), complexState)

	return c.checkState(message)
}

func (c *Complex) setDescription(message *tgbotapi.Message, complexState *ComplexState) error {
	description := message.Text
	if len(description) > 150 {
		sendMsg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("wrong_description_msg", message.From.LanguageCode))
		sendMsg.ParseMode = tgbotapi.ModeHTML
		_, err := c.bot.Send(sendMsg)
		return err
	}
	complexState.Description = description
	c.cache.Set(fmt.Sprintf("%v_complex", message.Chat.ID), complexState)

	return c.checkState(message)
}

func (c *Complex) setWorkHour(message *tgbotapi.Message, complexState *ComplexState) error {
	workHour := message.Text
	workHour, isValid := util.IsValidTimeRange(workHour)
	if !isValid {
		sendMsg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("wrong_work_hour_msg", message.From.LanguageCode))
		sendMsg.ParseMode = tgbotapi.ModeHTML
		_, err := c.bot.Send(sendMsg)
		return err
	}

	parts := strings.Split(workHour, "-")
	fromTime := parts[0]
	toTime := parts[1]

	layout := "15:04"
	startTime, _ := time.Parse(layout, fromTime)
	endTime, _ := time.Parse(layout, toTime)

	complexState.FromTime = startTime
	complexState.ToTime = endTime
	c.cache.Set(fmt.Sprintf("%v_complex", message.Chat.ID), complexState)

	return c.checkState(message)
}

func (c *Complex) setCardNumber(message *tgbotapi.Message, complexState *ComplexState) error {
	cardNumber := message.Text
	if !util.IsCardNumber(cardNumber) {
		sendMsg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("wrong_card_number_msg", message.From.LanguageCode))
		sendMsg.ParseMode = tgbotapi.ModeHTML
		_, err := c.bot.Send(sendMsg)
		return err
	}
	complexState.Card = cardNumber
	c.cache.Set(fmt.Sprintf("%v_complex", message.Chat.ID), complexState)

	return c.checkState(message)
}

func (c *Complex) setPhoneNumber(message *tgbotapi.Message, complexState *ComplexState) error {
	phoneNumber := message.Text
	if !util.IsValidPhone(phoneNumber) {
		sendMsg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("wrong_phone_number_msg", message.From.LanguageCode))
		sendMsg.ParseMode = tgbotapi.ModeHTML
		_, err := c.bot.Send(sendMsg)
		return err
	}
	complexState.PhoneNumber = phoneNumber
	c.cache.Set(fmt.Sprintf("%v_complex", message.Chat.ID), complexState)

	return c.checkState(message)
}

func (c *Complex) createComplex(message *tgbotapi.Message, complexState *ComplexState) error {
	complex := &models.CreateComplex{
		OwnerId:     fmt.Sprintf("%v", message.Chat.ID),
		Name:        complexState.Name,
		CategoryId:  complexState.CategoryId,
		RegionId:    complexState.RegionId,
		ImgUrls:     complexState.Pictures,
		Cost:        complexState.Price,
		Address:     complexState.Address,
		Lat:         complexState.Lat,
		Long:        complexState.Lng,
		FromTime:    roundToNearestHour(complexState.FromTime),
		ToTime:      roundToNearestHour(complexState.ToTime),
		PlasticCard: complexState.Card,
		Duration:    60,
		PhoneNumber: complexState.PhoneNumber,
		Description: complexState.Description,
	}

	_, err := c.pgStore.Complex().Create(context.Background(), complex)
	if err != nil {
		return err
	}

	c.cache.Delete(fmt.Sprintf("%v_complex", message.Chat.ID))

	msg := tgbotapi.NewMessage(message.Chat.ID, c.cfg.GetText("success_msg", message.From.LanguageCode))
	c.bot.Send(msg)
	 
	// send to all users notification that new stadium is created
	go c.sendToClientsComplexCreatedMsg(complexState, message.Chat.ID)

	return common.SendMainMenu(c.bot, message, c.cfg)
}

func roundToNearestHour(inputTime time.Time) string {
	roundedTime := inputTime.Round(time.Hour)
	return roundedTime.Format("15:04")
}


func (c *Complex) sendToClientsComplexCreatedMsg(complexState *ComplexState, tegId int64) {
	_, totalCount, err := c.pgStore.User().GetAll(context.Background(), 0, 10)
	if err != nil {
		fmt.Printf(`Error getting all users: %v`, err)
	}

	bot, err := tgbotapi.NewBotAPI(c.cfg.Telegram.ClientBotTokenProd)
	if err != nil {
		fmt.Printf(`Error creating bot: %v`, err)
	}

	offset := 0
	for offset < totalCount {
		users, _, err := c.pgStore.User().GetAll(context.Background(), offset, 10)
		if err != nil {
			fmt.Printf(`Error getting all users: %v`, err)
		}

		for _, user := range users {

			newComplexCreatedMsg := c.cfg.GetText("new_complex_added", user.LanguageCode)
			newComplexCreatedMsg += "\n" + c.cfg.GetText("edit_name_msg", user.LanguageCode) + ": "+ complexState.Name
			newComplexCreatedMsg += "\n"+ c.cfg.GetText("stadium_address_msg", user.LanguageCode) + ": " + complexState.Address
			newComplexCreatedMsg += "\n✅"

			chatId, err := strconv.Atoi(user.TelegramId)
			if err != nil {
				fmt.Printf(`Error when parsing Telegram ID: %v`, err)
			}

			if tegId == int64(chatId) {
				continue
			}
			
			msg := tgbotapi.NewMessage(int64(chatId), newComplexCreatedMsg)
			msg.ParseMode = "HTML"
			_, err = bot.Send(msg)
			if err != nil {
				fmt.Println("o.bot.Send [sendToClient] err: ", err.Error(), " chatId: ", chatId)
			}
		}
		offset += 10
	}
}