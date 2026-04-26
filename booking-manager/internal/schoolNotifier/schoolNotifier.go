package schoolNotifier

import "context"

type SchoolNotifier interface {
	SendMessage(ctx context.Context, user string, message string) error
}
