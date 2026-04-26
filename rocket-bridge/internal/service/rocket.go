package service

import (
	"context"
	"fmt"
	"log"
	"os"
	"rocket-bridge/internal/models"
	"rocket-bridge/internal/pb/booking"
	"rocket-bridge/internal/repository"
	"rocket-bridge/internal/rocket"
)

type Service struct {
	repo      repository.RocketRepository
	rocket    *rocket.Client
	manClient booking.BookingServiceClient
}

func NewService(repo repository.RocketRepository, rocketBot *rocket.Client, managerClient booking.BookingServiceClient) *Service {
	return &Service{
		repo:      repo,
		rocket:    rocketBot,
		manClient: managerClient,
	}
}

func (s *Service) SendNotification(ctx context.Context, receiver string, message string) error {

	// достать токен
	var authData models.AuthData
	authData, err := s.repo.GetToken(ctx)
	if err != nil {
		return err
	}

	// проверка токена

	err = s.rocket.SendMessage(ctx, authData.UserID, authData.AuthToken, receiver, message)

	if err != nil {
		err = s.Auth(ctx)
		if err != nil {
			return fmt.Errorf("ошибка авторизации токена: %v", err)
		}
		err := s.rocket.SendMessage(ctx, authData.UserID, authData.AuthToken, receiver, message)
		log.Printf("ошибка отправки сообщения в рокет: %v", err)
		return fmt.Errorf("ошибка отправки сообщения в рокет: %v", err)
	}

	err = s.repo.SaveMessage(ctx, receiver, message)
	if err != nil {
		log.Printf("ошибка сохранеия сообщения в рокет базе: %v", err)
		return fmt.Errorf("ошибка сохранеия сообщения в рокет базе: %v", err)
	}
	return nil
}

func (s *Service) Auth(ctx context.Context) error {
	var loginResponse models.AuthResponse
	loginResponse, err := s.rocket.Auth(ctx)
	if err != nil {
		log.Printf("ошибка rocket.Auth в рокет: %v", err)
		return fmt.Errorf("ошибка rocket.Auth в рокет: %v", err)
	}
	err = s.repo.SaveToken(ctx, os.Getenv("ROCKET_LOGIN"), loginResponse.Data.UserID, loginResponse.Data.AuthToken)
	if err != nil {
		return fmt.Errorf("ошибка repo.SaveToken: %v", err)
	}

	return nil
}
