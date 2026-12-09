package grpc

import (
	"context"
	"fmt"
	"time"

	proto "smart-parking/shared/proto"

	grpcclient "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// SessionClient отвечает за связь с session-service.
type SessionClient struct {
	Client proto.SessionServiceClient
	Conn   *grpcclient.ClientConn
}

// NewSessionClient создаёт подключение к session-service.
func NewSessionClient(address string) (*SessionClient, error) {
	conn, err := grpcclient.NewClient(
		address,
		grpcclient.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to session-service: %w", err)
	}

	client := proto.NewSessionServiceClient(conn)

	return &SessionClient{
		Client: client,
		Conn:   conn,
	}, nil
}

// GetSessionInfo получает информацию о парковочной сессии.
func (c *SessionClient) GetSessionInfo(
	ctx context.Context,
	sessionID string,
) (*proto.GetSessionInfoResponse, error) {

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	response, err := c.Client.GetSessionInfo(
		ctx,
		&proto.GetSessionInfoRequest{
			SessionId: sessionID,
		},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get session info: %w", err)
	}

	return response, nil
}

func (c *SessionClient) CloseSession(ctx context.Context, sessionID string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := c.Client.CloseSession(ctx, &proto.CloseSessionRequest{
		SessionId: sessionID,
	})

	if err != nil {
		return fmt.Errorf("failed to close parking session: %w", err)
	}

	return nil
}

// Close закрывает gRPC-соединение.
func (c *SessionClient) Close() error {
	return c.Conn.Close()
}
