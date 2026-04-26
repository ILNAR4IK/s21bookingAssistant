package grpc

import (
	"context"
	pb "telegram-notifier/internal/pb/notifier"
	"telegram-notifier/internal/service"
)

type NotifierGRPCServer struct {
	pb.UnimplementedNotifierServiceServer
	service service.Notifier
}

func NewNotifierGRPCServer(srv service.Notifier) *NotifierGRPCServer {
	return &NotifierGRPCServer{
		service: srv,
	}
}

func (s *NotifierGRPCServer) SendNotification(ctx context.Context, req *pb.NotificationRequest) (*pb.NotificationResponse, error) {
	err := s.service.SendSimpleNotification(ctx, req.UserId, req.Text)
	return &pb.NotificationResponse{Success: err == nil}, err
}

func (s *NotifierGRPCServer) SendInteraction(ctx context.Context, req *pb.InteractionRequest) (*pb.NotificationResponse, error) {
	err := s.service.SendInteraction(ctx, req.UserId, req.Text, req.Buttons)
	return &pb.NotificationResponse{Success: err == nil}, err
}
