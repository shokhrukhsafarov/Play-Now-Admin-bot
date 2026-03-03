package order

import (
	"context"
	"fmt"
	"project/models"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (o *Order) GetListExtraLesson(message *tgbotapi.Message) error {
	var (
		chatId = message.Chat.ID
	)

	extraLessons, err := o.pgStorage.ExtraLesson().GetList(
		context.Background(),
		&models.GetListExtraLessonRequest{
			OwnerId: fmt.Sprintf("%v", chatId),
		},
	)
	if err != nil {
		return err
	}

	if extraLessons.Count == 0 {
		sendMsg := tgbotapi.NewMessage(chatId, o.cfg.GetText("no_extra_lesson_msg", message.From.LanguageCode))
		_, err := o.bot.Send(sendMsg)
		return err
	}

	for _, v := range extraLessons.ExtraLessons {
		timeSlots := strings.Join(v.Time, ", ")

		text := fmt.Sprintf(
			"%v: %v\n\n%v: %v\n%v: %v",
			o.cfg.GetText("stadium_name_msg", message.From.LanguageCode),
			v.Complex.Name,
			o.cfg.GetText("day_msg", message.From.LanguageCode),
			o.cfg.GetText(string(v.Day), message.From.LanguageCode),
			o.cfg.GetText("time_msg", message.From.LanguageCode),
			timeSlots,
		)

		inlineKeyboard := tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData(o.cfg.GetText("delete_client_btn", message.From.LanguageCode), fmt.Sprintf("delete-extra_%v", v.Id)),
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

func (o *Order) DeleteExtraLesson(extraLessonId string, query *tgbotapi.CallbackQuery) error {
	_, err := o.pgStorage.ExtraLesson().Delete(
		context.Background(),
		&models.ExtraLessonPrimaryKey{
			Id: extraLessonId,
		},
	)
	if err != nil {
		return err
	}

	deleteMsg := tgbotapi.NewEditMessageText(query.Message.Chat.ID, query.Message.MessageID, o.cfg.GetText("extra_lesson_deleted_msg", query.From.LanguageCode))
	_, err = o.bot.Send(deleteMsg)
	return err
}
