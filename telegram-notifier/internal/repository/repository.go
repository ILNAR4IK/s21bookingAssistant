package repository

import "context"

type ChatRepository interface {
	SaveChatID(ctx context.Context, chatID int64) error
	GetChatID(ctx context.Context, schoolLogin string) (int64, error)

	// для машины состояний
	GetStep(ctx context.Context, chatID int64) (string, error)
	UpdateStep(ctx context.Context, chatID int64, step string) error
	UpdateLogin(ctx context.Context, chatID int64, login string) error
	GetLoginByChatID(ctx context.Context, chatID int64) (string, error)
}
