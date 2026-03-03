package stadium

import (
	"errors"
	"fmt"
	"project/telegram/common"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type ComplexState struct {
	Name        string
	CategoryId  string
	RegionId    string
	Pictures    []string
	Price       int
	Lat         float64
	Lng         float64
	Address     string
	Description string
	FromTime    time.Time
	ToTime      time.Time
	Card        string
	PhoneNumber string
}

func (c *Complex) Handler(message *tgbotapi.Message) error {
	if message.Text == c.cfg.GetText("create_complex_msg", message.From.LanguageCode) {
		return c.checkState(message)
	} else if message.Text == c.cfg.GetText("back_btn", message.From.LanguageCode) {
		return c.backButton(message)
	}
	return c.acceptMsg(message)
}

func (c *Complex) checkState(message *tgbotapi.Message) error {
	complexState := &ComplexState{}

	value, found := c.cache.Get(fmt.Sprintf("%v_complex", message.Chat.ID))
	if !found {
		c.cache.Set(fmt.Sprintf("%v_complex", message.Chat.ID), complexState)
		value = complexState
	}

	complexState = value.(*ComplexState)
	switch {
	case complexState.Name == "":
		return c.sendStadiumNameMsg(message)
	case complexState.CategoryId == "":
		return c.sendCategoryMsg(message)
	case complexState.RegionId == "":
		return c.sendRegionMsg(message)
	case len(complexState.Pictures) == 0:
		return c.sendPictureMsg(message)
	case complexState.Price == 0:
		return c.sendPriceMsg(message)
	case complexState.Address == "":
		return c.sendAddressMsg(message)
	case complexState.Lat == 0:
		return c.sendLocationMsg(message)
	case complexState.Description == "":
		return c.sendDescriptionMsg(message)
	case complexState.FromTime.IsZero() || complexState.ToTime.IsZero():
		return c.sendWorkHourMsg(message)
	case complexState.Card == "":
		return c.sendCardNumberMsg(message)
	case complexState.PhoneNumber == "":
		return c.sendPhoneNumberMsg(message)
	default:
		return c.createComplex(message, complexState)
	}
}

func (c *Complex) acceptMsg(message *tgbotapi.Message) error {
	value, found := c.cache.Get(fmt.Sprintf("%v_complex", message.Chat.ID))
	if !found {
		return errors.New("Complex state is not found inside acceptMsg")
	}

	complexState := value.(*ComplexState)
	switch {
	case complexState.Name == "":
		return c.setStadiumName(message, complexState)
	case complexState.CategoryId == "":
		return c.setCategory(message, complexState)
	case complexState.RegionId == "":
		return c.setRegion(message, complexState)
	case complexState.Price == 0:
		return c.setPrice(message, complexState)
	case complexState.Address == "":
		return c.setAddress(message, complexState)
	case complexState.Lat == 0:
		return c.setLocation(message, complexState)
	case complexState.Description == "":
		return c.setDescription(message, complexState)
	case complexState.FromTime.IsZero() || complexState.ToTime.IsZero():
		return c.setWorkHour(message, complexState)
	case complexState.Card == "":
		return c.setCardNumber(message, complexState)
	case complexState.PhoneNumber == "":
		return c.setPhoneNumber(message, complexState)
	}
	return nil
}

func (c *Complex) backButton(message *tgbotapi.Message) error {
	value, found := c.cache.Get(fmt.Sprintf("%v_complex", message.Chat.ID))
	if !found {
		return errors.New("Complex state is not found inside backButton")
	}

	complexState := value.(*ComplexState)
	switch {
	case complexState.Name == "":
		c.cache.Delete(fmt.Sprintf("%v_complex", message.Chat.ID))
		return common.SendMainMenu(c.bot, message, c.cfg)
	case complexState.CategoryId == "":
		complexState.Name = ""
		return c.checkState(message)
	case complexState.RegionId == "":
		complexState.CategoryId = ""
		return c.checkState(message)
	case len(complexState.Pictures) == 0:
		complexState.RegionId = ""
		return c.checkState(message)
	case complexState.Price == 0:
		complexState.Pictures = []string{}
		return c.checkState(message)
	case complexState.Address == "":
		complexState.Price = 0
		return c.checkState(message)
	case complexState.Lat == 0:
		complexState.Address = ""
		return c.checkState(message)
	case complexState.Description == "":
		complexState.Lat = 0
		return c.checkState(message)
	case complexState.FromTime.IsZero() || complexState.ToTime.IsZero():
		complexState.Description = ""
		return c.checkState(message)
	case complexState.Card == "":
		complexState.FromTime = time.Time{}
		complexState.ToTime = time.Time{}
		return c.checkState(message)
	case complexState.PhoneNumber == "":
		complexState.Card = ""
		return c.checkState(message)
	default:
		return nil
	}
}
