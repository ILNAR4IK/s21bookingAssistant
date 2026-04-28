package service

import (
	"context"
	"fmt"
	"github.com/mymmrac/telego"
	"log"
	"strconv"
	"telegram-notifier/internal/models"
	bkng "telegram-notifier/internal/pb/booking"
	col_pb "telegram-notifier/internal/pb/collector"
	"telegram-notifier/internal/repository"
)

type Service struct {
	repo            repository.ChatRepository
	bot             *telego.Bot
	collectorClient col_pb.CollectorServiceClient
	managerClient   bkng.BookingServiceClient
}

func NewService(repo repository.ChatRepository, bot *telego.Bot, colClient col_pb.CollectorServiceClient, managerClient bkng.BookingServiceClient) *Service {
	return &Service{
		repo:            repo,
		bot:             bot,
		collectorClient: colClient,
		managerClient:   managerClient,
	}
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
		TgChatId: chatID,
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

func (s *Service) GetUpdate(ctx context.Context, chatID int64) (models.StatusUpdate, error) {
	updates, err := s.managerClient.UpdateState(ctx, &bkng.UpdateRequest{
		ChatId: strconv.FormatInt(chatID, 10),
	})
	if err != nil {
		log.Printf("ошибка Get Updates in telegram notifier: %v", err)
	}

	if updates.GetAvailableProjects() == nil && updates.GetActiveRegistrations() == nil {
		log.Print("nil pointer в get updates from booking mng")
		return models.StatusUpdate{}, nil
	}
	log.Printf("размер возвращаемоего &updateResponse.AvailableProjects: %d", len(updates.AvailableProjects))

	var updatesMsg = models.StatusUpdate{}

	if updates.AvailableProjects != nil {
		for _, v := range updates.AvailableProjects {
			updatesMsg.Projects = append(updatesMsg.Projects, models.AvailableProject{
				ProjectName: v.GetProjectName(),
				SlotsCount:  int(v.GetSlotsCount()),
				ClosestSlot: v.GetClosestSlot().AsTime(),
				ProjectId:   v.GetProjectId(),
				UpdatedAt:   v.GetUpdatedAt().AsTime(),
			})
		}
	}
	log.Printf("размер updatesMsg.Projects %d", len(updatesMsg.Projects))

	if updates.ActiveRegistrations != nil {
		for _, i := range updates.ActiveRegistrations {
			updatesMsg.Registrations = append(updatesMsg.Registrations, models.ActiveRegistration{
				ProjectName:      i.ProjectName,
				StartTime:        i.StartTime.AsTime(),
				ReviewerLogin:    i.ReviewerLogin,
				ReviewerLocation: i.ReviewerLocation,
				ProjectId:        i.ProjectId,
			})
		}

	}
	log.Printf("размер updatesMsg.Registrations %d", len(updatesMsg.Registrations))
	return updatesMsg, nil
}
