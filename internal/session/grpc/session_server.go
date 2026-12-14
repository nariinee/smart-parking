package grpc

import (
	"context"

	"smart-parking/internal/session/service"
	proto "smart-parking/shared/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type SessionGRPCServer struct {
	proto.UnimplementedSessionServiceServer
	Service *service.SessionService
}

func NewSessionGRPCServer(
	sessionService *service.SessionService,
) *SessionGRPCServer {
	return &SessionGRPCServer{
		Service: sessionService,
	}
}

func (s *SessionGRPCServer) GetSessionInfo(
	ctx context.Context,
	req *proto.GetSessionInfoRequest,
) (*proto.GetSessionInfoResponse, error) {
	session, price, err := s.Service.GetSessionInfo(
		ctx,
		req.GetSessionId(),
	)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &proto.GetSessionInfoResponse{
		Id:           session.ID.String(),
		CarNumber:    session.CarNumber,
		ZoneId:       session.ZoneID.String(),
		TariffId:     session.TariffID.String(),
		StartedAt:    session.StartedAt.Format("2006-01-02T15:04:05Z07:00"),
		Status:       session.Status,
		PricePerHour: price,
	}, nil
}

func (s *SessionGRPCServer) CloseSession(
	ctx context.Context,
	req *proto.CloseSessionRequest,
) (*proto.CloseSessionResponse, error) {

	err := s.Service.CloseSession(ctx, req.GetSessionId())
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &proto.CloseSessionResponse{
		Success: true,
		Message: "Parking session closed successfully",
	}, nil
}
