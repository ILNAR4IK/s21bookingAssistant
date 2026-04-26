package repository

import (
	"context"
	"rocket-bridge/internal/models"
)

type RocketRepository interface {
	SaveMessage(ctx context.Context, receiver string, message string) error
	GetToken(ctx context.Context) (models.AuthData, error)
	SaveToken(ctx context.Context, user string, userID string, authToken string) error
}
