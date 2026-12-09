package grpc

import (
	"context"
	"errors"
	"testing"
	"time"

	"smart-parking/services/session/service"
	"smart-parking/shared/models"
	proto "smart-parking/shared/proto"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeSessionRepository struct {
	session       *models.Session
	price         float64
	getError      error
	priceError    error
	closeError    error
	closedSession bool
}

func (f *fakeSessionRepository) Create(
	ctx context.Context,
	session *models.Session,
) error {
	return nil
}

func (f *fakeSessionRepository) GetByID(
	ctx context.Context,
	sessionID string,
) (*models.Session, error) {
	if f.getError != nil {
		return nil, f.getError
	}
	return f.session, nil
}

func (f *fakeSessionRepository) GetPricePerHour(
	ctx context.Context,
	tariffID string,
) (float64, error) {
	if f.priceError != nil {
		return 0, f.priceError
	}
	return f.price, nil
}

func (f *fakeSessionRepository) CloseSession(
	ctx context.Context,
	sessionID string,
) error {
	if f.closeError != nil {
		return f.closeError
	}
	f.closedSession = true
	return nil
}

func createTestGRPCServer() (*SessionGRPCServer, *fakeSessionRepository) {
	repo := &fakeSessionRepository{
		session: &models.Session{
			ID:        uuid.New(),
			CarNumber: "A123BC",
			ZoneID:    uuid.New(),
			TariffID:  uuid.New(),
			StartedAt: time.Date(
				2026, 12, 8, 10, 0, 0, 0, time.UTC,
			),
			Status: "ACTIVE",
		},
		price: 100,
	}

	sessionService := service.NewSessionService(
		repo,
		nil,
		nil,
	)

	server := NewSessionGRPCServer(sessionService)

	return server, repo
}

func TestNewSessionGRPCServer(t *testing.T) {
	server, _ := createTestGRPCServer()

	if server == nil {
		t.Fatal("expected server, got nil")
	}

	if server.Service == nil {
		t.Fatal("expected session service, got nil")
	}
}

func TestGetSessionInfo(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*fakeSessionRepository)
		wantError bool
		wantCode  codes.Code
	}{
		{
			name: "success",
		},
		{
			name: "repository error",
			setup: func(repo *fakeSessionRepository) {
				repo.getError = errors.New("database error")
			},
			wantError: true,
			wantCode:  codes.NotFound,
		},
		{
			name: "inactive session",
			setup: func(repo *fakeSessionRepository) {
				repo.session.Status = "CLOSED"
			},
			wantError: true,
			wantCode:  codes.NotFound,
		},
		{
			name: "tariff error",
			setup: func(repo *fakeSessionRepository) {
				repo.priceError = errors.New("tariff not found")
			},
			wantError: true,
			wantCode:  codes.NotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, repo := createTestGRPCServer()

			if tt.setup != nil {
				tt.setup(repo)
			}

			response, err := server.GetSessionInfo(
				context.Background(),
				&proto.GetSessionInfoRequest{
					SessionId: repo.session.ID.String(),
				},
			)

			if tt.wantError {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if status.Code(err) != tt.wantCode {
					t.Errorf(
						"expected code %v, got %v",
						tt.wantCode,
						status.Code(err),
					)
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

			if response.Id != repo.session.ID.String() {
				t.Errorf("unexpected session ID: %s", response.Id)
			}

			if response.CarNumber != "A123BC" {
				t.Errorf("unexpected car number: %s", response.CarNumber)
			}

			if response.ZoneId != repo.session.ZoneID.String() {
				t.Errorf("unexpected zone ID: %s", response.ZoneId)
			}

			if response.TariffId != repo.session.TariffID.String() {
				t.Errorf("unexpected tariff ID: %s", response.TariffId)
			}

			if response.PricePerHour != 100 {
				t.Errorf("expected price 100, got %v", response.PricePerHour)
			}

			if response.Status != "ACTIVE" {
				t.Errorf("unexpected status: %s", response.Status)
			}

			if response.StartedAt == "" {
				t.Error("expected started_at to be set")
			}
		})
	}
}

func TestCloseSession(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*fakeSessionRepository)
		wantError bool
		wantCode  codes.Code
	}{
		{
			name: "success",
		},
		{
			name: "invalid UUID",
			setup: func(repo *fakeSessionRepository) {
				// Ошибка возникает на уровне сервиса.
			},
			wantError: true,
			wantCode:  codes.NotFound,
		},
		{
			name: "repository error",
			setup: func(repo *fakeSessionRepository) {
				repo.getError = errors.New("database error")
			},
			wantError: true,
			wantCode:  codes.NotFound,
		},
		{
			name: "inactive session",
			setup: func(repo *fakeSessionRepository) {
				repo.session.Status = "CLOSED"
			},
			wantError: true,
			wantCode:  codes.NotFound,
		},
		{
			name: "close error",
			setup: func(repo *fakeSessionRepository) {
				repo.closeError = errors.New("cannot close session")
			},
			wantError: true,
			wantCode:  codes.NotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, repo := createTestGRPCServer()

			if tt.setup != nil {
				tt.setup(repo)
			}

			sessionID := repo.session.ID.String()

			if tt.name == "invalid UUID" {
				sessionID = "invalid-uuid"
			}

			response, err := server.CloseSession(
				context.Background(),
				&proto.CloseSessionRequest{
					SessionId: sessionID,
				},
			)

			if tt.wantError {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if status.Code(err) != tt.wantCode {
					t.Errorf(
						"expected code %v, got %v",
						tt.wantCode,
						status.Code(err),
					)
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

			if !response.Success {
				t.Error("expected Success to be true")
			}

			if response.Message != "Parking session closed successfully" {
				t.Errorf("unexpected message: %s", response.Message)
			}

			if !repo.closedSession {
				t.Error("expected repository to close session")
			}
		})
	}
}
