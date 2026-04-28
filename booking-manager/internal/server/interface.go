package server

import (
	book_pb "booking-manager/internal/pb/booking"
	"context"
)

type BookingService interface {
	OnProjectReady(ctx context.Context, req *book_pb.ProjectReadyRequest) (*book_pb.Response, error)
	OnUserDecision(ctx context.Context, req *book_pb.UserDecisionRequest) (*book_pb.Response, error)
	SendAlert(ctx context.Context, req *book_pb.AlertRequest) (*book_pb.Response, error)
	SaveSoonProject(ctx context.Context, req *book_pb.SaveSoonProjectRequest) (*book_pb.Response, error)
	UpdateState(ctx context.Context, req *book_pb.UpdateRequest) (*book_pb.UpdateResponse, error)
	SaveSchoolLogin(ctx context.Context, req *book_pb.SaveLoginRequest) (*book_pb.SaveLoginResponse, error)
}
