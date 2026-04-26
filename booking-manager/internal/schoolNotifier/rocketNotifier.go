package schoolNotifier

import (
	"booking-manager/internal/pb/rocket"
	"context"
	"log"
)

type RocketNotifier struct {
	client rocket.RocketServiceClient
}

func NewRocketNotifier(client rocket.RocketServiceClient) *RocketNotifier {
	return &RocketNotifier{client: client}
}

func (r *RocketNotifier) SendMessage(ctx context.Context, user string, message string) error {
	resp, err := r.client.SendNotification(ctx, &rocket.NotificationRequest{
		Receiver: user,
		Text:     message,
	})
	if err != nil {
		log.Printf("error sendMessage to RocketNotifier over grpc:%v ", err)
		return err
	}

	if resp.Success != true {
		log.Println("RocketNotifier response != true")
		return nil
	}
	log.Println("success RocketNotifier response ")
	return nil
}
