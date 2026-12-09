package grpc

import (
	"context"
	"errors"
	"strings"
	"testing"

	proto "smart-parking/shared/proto"

	grpcclient "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type fakeSessionServiceClient struct {
	getResponse *proto.GetSessionInfoResponse
	getError    error
	closeError  error
	receivedID  string
	closedID    string
}

func (f *fakeSessionServiceClient) GetSessionInfo(
	ctx context.Context,
	req *proto.GetSessionInfoRequest,
	opts ...grpcclient.CallOption,
) (*proto.GetSessionInfoResponse, error) {
	f.receivedID = req.GetSessionId()

	if f.getError != nil {
		return nil, f.getError
	}

	return f.getResponse, nil
}

func (f *fakeSessionServiceClient) CloseSession(
	ctx context.Context,
	req *proto.CloseSessionRequest,
	opts ...grpcclient.CallOption,
) (*proto.CloseSessionResponse, error) {
	f.closedID = req.GetSessionId()

	if f.closeError != nil {
		return nil, f.closeError
	}

	return &proto.CloseSessionResponse{
		Success: true,
		Message: "Closed",
	}, nil
}

func TestNewSessionClient(t *testing.T) {
	client, err := NewSessionClient("passthrough:///test-session-service")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if client == nil {
		t.Fatal("expected client, got nil")
	}

	if client.Client == nil {
		t.Error("expected gRPC client, got nil")
	}

	if client.Conn == nil {
		t.Fatal("expected gRPC connection, got nil")
	}

	if err := client.Close(); err != nil {
		t.Errorf("failed to close connection: %v", err)
	}
}

func TestGetSessionInfo(t *testing.T) {
	tests := []struct {
		name      string
		response  *proto.GetSessionInfoResponse
		clientErr error
		wantError bool
	}{
		{
			name: "success",
			response: &proto.GetSessionInfoResponse{
				Id:           "session-123",
				CarNumber:    "A123BC",
				Status:       "ACTIVE",
				PricePerHour: 100,
			},
		},
		{
			name:      "grpc error",
			clientErr: errors.New("connection failed"),
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeSessionServiceClient{
				getResponse: tt.response,
				getError:    tt.clientErr,
			}

			client := &SessionClient{
				Client: fake,
			}

			response, err := client.GetSessionInfo(
				context.Background(),
				"session-123",
			)

			if tt.wantError {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if !strings.Contains(err.Error(), "failed to get session info") {
					t.Errorf("unexpected error message: %v", err)
				}

				if response != nil {
					t.Error("expected nil response on error")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if response == nil {
				t.Fatal("expected response, got nil")
			}

			if response.Id != "session-123" {
				t.Errorf("unexpected session ID: %s", response.Id)
			}

			if response.CarNumber != "A123BC" {
				t.Errorf("unexpected car number: %s", response.CarNumber)
			}

			if response.Status != "ACTIVE" {
				t.Errorf("unexpected status: %s", response.Status)
			}

			if response.PricePerHour != 100 {
				t.Errorf("expected price 100, got %v", response.PricePerHour)
			}

			if fake.receivedID != "session-123" {
				t.Errorf("unexpected request ID: %s", fake.receivedID)
			}
		})
	}
}

func TestCloseSession(t *testing.T) {
	tests := []struct {
		name      string
		clientErr error
		wantError bool
	}{
		{
			name: "success",
		},
		{
			name:      "grpc error",
			clientErr: errors.New("connection failed"),
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeSessionServiceClient{
				closeError: tt.clientErr,
			}

			client := &SessionClient{
				Client: fake,
			}

			err := client.CloseSession(
				context.Background(),
				"session-123",
			)

			if tt.wantError {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if !strings.Contains(err.Error(), "failed to close parking session") {
					t.Errorf("unexpected error message: %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if fake.closedID != "session-123" {
				t.Errorf("unexpected closed session ID: %s", fake.closedID)
			}
		})
	}
}

func TestSessionClientClose(t *testing.T) {
	conn, err := grpcclient.NewClient(
		"passthrough:///test-session-service",
		grpcclient.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("failed to create connection: %v", err)
	}

	client := &SessionClient{
		Conn: conn,
	}

	if err := client.Close(); err != nil {
		t.Errorf("unexpected close error: %v", err)
	}
}
