package telegram

import (
	"context"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"log"
	"telegram-notifier/internal/service"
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
		Text:   "Type in your login to s21 platform",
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
	}
	return err
}
