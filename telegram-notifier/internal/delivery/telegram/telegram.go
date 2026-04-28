package telegram

import (
	"context"
	"fmt"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"log"
	"telegram-notifier/internal/models"
	"telegram-notifier/internal/service"
	"time"
)

type BotHandler struct {
	bot     *telego.Bot
	service service.Notifier
}

func NewBotHandler(bot *telego.Bot, srv service.Notifier) *BotHandler {
	return &BotHandler{
		bot:     bot,
		service: srv,
	}
}

func (h *BotHandler) Init(bh *th.BotHandler) {
	bh.Handle(h.HandleStart, th.CommandEqual("start"))
	bh.Handle(h.HandleMessage, th.AnyMessageWithText())
}

func (h *BotHandler) HandleStart(c *th.Context, update telego.Update) error {
	chatID := update.Message.Chat.ID
	dbCtx := context.Background()
	textLogin := update.Message.Text
	log.Printf("handling start: chatid %d, textlogin %s", chatID, textLogin)

	err := h.service.SetStep(chatID, "WAITING_LOGIN")
	if err != nil {
		log.Printf("Error setting step Waiting_login in handleStart: %v", err)
	}
	_, err = c.Bot().SendMessage(dbCtx, &telego.SendMessageParams{
		ChatID: telego.ChatID{ID: chatID},
		Text:   "Введите логин от s21 платформы",
	})
	return err
}

func (h *BotHandler) HandleMessage(c *th.Context, update telego.Update) error {
	chatID := update.Message.Chat.ID
	text := update.Message.Text
	dbCtx := context.Background()

	step := h.service.GetConversationStep(chatID)

	log.Printf("handling message: chatid %d, text %s, step %s", chatID, text, step)

	var err error
	switch step {
	case "WAITING_LOGIN":
		_ = h.service.UpdateLogin(chatID, text)
		_, err = c.Bot().SendMessage(dbCtx, &telego.SendMessageParams{
			ChatID: telego.ChatID{ID: chatID},
			Text:   "Отлично, теперь пришли свой пароль",
		})
		_ = h.service.SetStep(chatID, "WAITING_PASSWORD")
	case "WAITING_PASSWORD":
		regErr := h.service.FinalizeRegistration(chatID, text)
		msg := "Ты успешно привязан"
		if regErr != nil {
			log.Printf("Ошибка финализцаии авторизации: %v", regErr)
			msg = "Ошибка авторизации"
			_ = h.service.SetStep(chatID, "START")
			return nil
		}

		_, err = c.Bot().SendMessage(dbCtx, &telego.SendMessageParams{
			ChatID: telego.ChatID{ID: chatID},
			Text:   msg,
		})

		_ = h.service.SetStep(chatID, "READY")
	default:
		if text == "/start" {
			_, err = c.Bot().SendMessage(dbCtx, &telego.SendMessageParams{
				ChatID: telego.ChatID{ID: chatID},
				Text:   "Введи свой логин от платформы школа21",
			})
			err = h.service.SetStep(chatID, "WAITING_LOGIN")
			if err != nil {
				log.Printf("Error setting step Waiting_login in /start case: %v", err)
			}
		}
		if text == "/update" {
			_, err = c.Bot().SendMessage(dbCtx, &telego.SendMessageParams{
				ChatID: telego.ChatID{ID: chatID},
				Text:   "Щас обновим...",
			})
			updates, err := h.service.GetUpdate(dbCtx, chatID)
			if err != nil {
				log.Printf("Ошибка GetUpdates:%v", err)
			}
			updateMsg := ConvertProjectUpdate(updates)
			msg := updateMsg
			_, err = c.Bot().SendMessage(dbCtx, &telego.SendMessageParams{
				ChatID:    telego.ChatID{ID: chatID},
				Text:      msg,
				ParseMode: "HTML",
			})
			log.Printf("отправилил сообщение %s", msg)
		}
	}
	return err
}

func ConvertProjectUpdate(updates models.StatusUpdate) (text string) {
	log.Printf("зашли в ConvertProjectUpdate- количество ивентов : %v", len(updates.Projects)+len(updates.Registrations))
	if (len(updates.Projects) + len(updates.Registrations)) > 0 {
		pretext := "🔔 Кое что найдено: \n\n"
		var text1 string
		for _, v := range updates.Projects {
			timeTillSlot := int(v.ClosestSlot.Sub(time.Now()).Minutes())
			text1 = text1 + fmt.Sprintf("📘 %s:\n %d сл., ближайший через %d мин.\n"+
				"  <a href=\"https://platform.21-school.ru/calendar/review/%d\">Записаться</a> 📝 \n\n",
				v.ProjectName, v.SlotsCount,
				timeTillSlot, v.ProjectId)
		}
		var text2 string
		if len(updates.Registrations) > 0 {
			for _, v := range updates.Registrations {
				timeTillCheck := int(v.StartTime.Sub(time.Now()).Minutes())
				text2 = text2 + fmt.Sprintf(
					"проверка проекта %s у %s через %d мин\n",
					v.ProjectName, v.ReviewerLogin,
					timeTillCheck)
			}
		}
		text = pretext + text1 + text2
	} else {
		text = "пока что ничего не найдено. слотов для проверки проектов нет и к тебе тоже никто не записывался"
	}
	log.Printf("сообщение %s", text)
	return text
}
