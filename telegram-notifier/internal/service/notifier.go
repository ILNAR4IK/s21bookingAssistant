package service

import (
	"context"
	"fmt"
	"github.com/mymmrac/telego"
	col_pb "telegram-notifier/internal/pb/collector"
	"telegram-notifier/internal/repository"
)

type Notifier interface {
	SendSimpleNotification(ctx context.Context, userID string, text string) error
	SendInteraction(ctx context.Context, userID string, text string, button []string) error
	RegisterChat(ctx context.Context, userID string, chatID int64) error

	// Для машины состояний
	GetConversationStep(chatID int64) string
	SetStep(chatID int64, step string) error
	UpdateLogin(chatID int64, login string) error
	FinalizeRegistration(chatID int64, password string) error
}

type Service struct {
	repo            repository.ChatRepository
	bot             *telego.Bot
	collectorClient col_pb.CollectorServiceClient
}

func (s *Service) SendSimpleNotification(ctx context.Context, userID string, text string) error {
	chatID, err := s.repo.GetChatID(ctx, userID)
	if err != nil {
		return err
	}

	_, err = s.bot.SendMessage(ctx, &telego.SendMessageParams{
		ChatID: telego.ChatID{ID: chatID},
		Text:   text,
	})
	return err
}

func (s *Service) RegisterChat(ctx context.Context, userID string, chatID int64) error {
	return s.repo.SaveChatID(ctx, chatID)
}

func NewService(repo repository.ChatRepository, bot *telego.Bot, colClient col_pb.CollectorServiceClient) *Service {
	return &Service{
		repo:            repo,
		bot:             bot,
		collectorClient: colClient,
	}
}

func (s *Service) GetConversationStep(chatID int64) string {
	step, _ := s.repo.GetStep(context.Background(), chatID)
	if step == "" {
		return "START"
	}
	return step
}

func (s *Service) SetStep(chatID int64, step string) error {
	return s.repo.UpdateStep(context.Background(), chatID, step)
}
func (s *Service) UpdateLogin(chatID int64, login string) error {
	return s.repo.UpdateLogin(context.Background(), chatID, login)
}
func (s *Service) FinalizeRegistration(chatID int64, password string) error {
	ctx := context.Background()

	login, err := s.repo.GetLoginByChatID(ctx, chatID)
	if err != nil {
		return err
	}

	resp, err := s.collectorClient.AuthorizeUser(ctx, &col_pb.AuthRequest{
		Login:    login, //   задвоение логина ?
		Password: password,
		SchoolId: "6bfe3c56-0211-4fe1-9e59-51616caac4dd",
	})

	if err != nil {
		return err
	}

	if !resp.Success {
		return fmt.Errorf("auth failed: %s", resp.Message)
	}

	return s.repo.SaveChatID(ctx, chatID)
}

func (s *Service) SendInteraction(ctx context.Context, userID string, text string, buttons []string) error {
	chatID, err := s.repo.GetChatID(ctx, userID)
	if err != nil {
		return err
	}

	var row []telego.InlineKeyboardButton
	for _, btnText := range buttons {
		row = append(row, telego.InlineKeyboardButton{
			Text:         btnText,
			CallbackData: "action_" + btnText,
		})
	}

	_, err = s.bot.SendMessage(ctx, &telego.SendMessageParams{
		ChatID:      telego.ChatID{ID: chatID},
		Text:        text,
		ReplyMarkup: &telego.InlineKeyboardMarkup{InlineKeyboard: [][]telego.InlineKeyboardButton{row}},
	})

	return err
}
