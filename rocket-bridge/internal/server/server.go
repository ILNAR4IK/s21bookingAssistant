package server

import (
	"context"
	"rocket-bridge/internal/pb/rocket"
	"rocket-bridge/internal/service"
)

type RocketServer struct {
	rocket.UnimplementedRocketServiceServer
	service service.RocketNotifier
}

func NewRocketServer(srv service.RocketNotifier) *RocketServer {
	return &RocketServer{
		service: srv,
	}
}

func (s *RocketServer) SendNotification(ctx context.Context, req *rocket.NotificationRequest) (*rocket.NotificationResponse, error) {
	err := s.service.SendNotification(ctx, req.Receiver, req.Text)
	if err != nil {
		return &rocket.NotificationResponse{
			Success: false,
		}, err
	}
	return &rocket.NotificationResponse{
		Success: true,
	}, nil
}
