package service

import "context"

type RocketNotifier interface {
	SendNotification(ctx context.Context, user string, message string) error
}
