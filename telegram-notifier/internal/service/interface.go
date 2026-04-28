package service

import (
	"context"
	"telegram-notifier/internal/models"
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

	GetUpdate(ctx context.Context, chatID int64) (models.StatusUpdate, error)
}
