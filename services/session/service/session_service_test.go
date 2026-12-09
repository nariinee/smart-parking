package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"smart-parking/services/session/repository"
	"smart-parking/shared/models"
)

type fakeSessionRepository struct {
	session   *models.Session
	createErr error
	getErr    error
	price     float64
	priceErr  error
	closeErr  error
	created   bool
	closed    bool
}

func (f *fakeSessionRepository) Create(ctx context.Context, session *models.Session) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.session = session
	f.created = true
	return nil
}

func (f *fakeSessionRepository) GetByID(ctx context.Context, sessionID string) (*models.Session, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.session, nil
}

func (f *fakeSessionRepository) GetPricePerHour(ctx context.Context, tariffID string) (float64, error) {
	if f.priceErr != nil {
		return 0, f.priceErr
	}
	return f.price, nil
}

func (f *fakeSessionRepository) CloseSession(ctx context.Context, sessionID string) error {
	if f.closeErr != nil {
		return f.closeErr
	}
	f.closed = true
	return nil
}

func TestCreateSession(t *testing.T) {
	zoneID := uuid.New().String()
	tariffID := uuid.New().String()

	tests := []struct {
		name      string
		carNumber string
		zoneID    string
		tariffID  string
		createErr error
		wantErr   error
	}{
		{
			name:      "successful creation",
			carNumber: "A123BC",
			zoneID:    zoneID,
			tariffID:  tariffID,
		},
		{
			name:      "car number is normalized",
			carNumber: " a123bc ",
			zoneID:    zoneID,
			tariffID:  tariffID,
		},
		{
			name:      "invalid car number",
			carNumber: "A",
			zoneID:    zoneID,
			tariffID:  tariffID,
			wantErr:   ErrInvalidCarNumber,
		},
		{
			name:      "invalid zone UUID",
			carNumber: "A123BC",
			zoneID:    "wrong",
			tariffID:  tariffID,
			wantErr:   ErrInvalidUUID,
		},
		{
			name:      "invalid tariff UUID",
			carNumber: "A123BC",
			zoneID:    zoneID,
			tariffID:  "wrong",
			wantErr:   ErrInvalidUUID,
		},
		{
			name:      "repository error",
			carNumber: "A123BC",
			zoneID:    zoneID,
			tariffID:  tariffID,
			createErr: errors.New("database error"),
			wantErr:   errors.New("database error"),
		},
		{
			name:      "active session already exists",
			carNumber: "A123BC",
			zoneID:    zoneID,
			tariffID:  tariffID,
			createErr: repository.ErrActiveSessionExists,
			wantErr:   repository.ErrActiveSessionExists,
		},
		{
			name:      "tariff not found",
			carNumber: "A123BC",
			zoneID:    zoneID,
			tariffID:  tariffID,
			createErr: repository.ErrTariffNotFound,
			wantErr:   repository.ErrTariffNotFound,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &fakeSessionRepository{
				createErr: test.createErr,
			}

			service := NewSessionService(repo, nil, nil)

			session, err := service.CreateSession(
				context.Background(),
				test.carNumber,
				test.zoneID,
				test.tariffID,
			)

			if test.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if test.wantErr == ErrInvalidUUID || test.wantErr == ErrInvalidCarNumber ||
					test.wantErr == repository.ErrActiveSessionExists ||
					test.wantErr == repository.ErrTariffNotFound {
					if !errors.Is(err, test.wantErr) {
						t.Fatalf("expected error %v, got %v", test.wantErr, err)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if session == nil {
				t.Fatal("expected session, got nil")
			}

			if !repo.created {
				t.Fatal("session was not saved")
			}

			if session.Status != "ACTIVE" {
				t.Errorf("expected ACTIVE status, got %s", session.Status)
			}

			if session.CarNumber != "A123BC" {
				t.Errorf("expected normalized car number A123BC, got %s", session.CarNumber)
			}
		})
	}
}

func TestGetSessionInfo(t *testing.T) {
	session := &models.Session{
		ID:        uuid.New(),
		TariffID:  uuid.New(),
		CarNumber: "A123BC",
		Status:    "ACTIVE",
	}

	tests := []struct {
		name     string
		session  *models.Session
		getErr   error
		price    float64
		priceErr error
		wantErr  bool
	}{
		{
			name:    "successful retrieval",
			session: session,
			price:   100,
		},
		{
			name:    "repository error",
			session: session,
			getErr:  errors.New("database error"),
			wantErr: true,
		},
		{
			name: "session is not active",
			session: &models.Session{
				ID:     uuid.New(),
				Status: "CLOSED",
			},
			wantErr: true,
		},
		{
			name:     "tariff retrieval error",
			session:  session,
			priceErr: errors.New("tariff error"),
			wantErr:  true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &fakeSessionRepository{
				session:  test.session,
				getErr:   test.getErr,
				price:    test.price,
				priceErr: test.priceErr,
			}

			service := NewSessionService(repo, nil, nil)

			result, price, err := service.GetSessionInfo(
				context.Background(),
				uuid.New().String(),
			)

			if test.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result == nil {
				t.Fatal("expected session, got nil")
			}

			if price != test.price {
				t.Errorf("expected price %f, got %f", test.price, price)
			}
		})
	}
}

func TestCloseSession(t *testing.T) {
	sessionID := uuid.New().String()

	tests := []struct {
		name     string
		session  *models.Session
		getErr   error
		closeErr error
		wantErr  bool
	}{
		{
			name: "successful close",
			session: &models.Session{
				ID:     uuid.MustParse(sessionID),
				Status: "ACTIVE",
			},
		},
		{
			name:    "invalid UUID",
			wantErr: true,
		},
		{
			name:    "repository get error",
			getErr:  errors.New("database error"),
			wantErr: true,
		},
		{
			name: "session is not active",
			session: &models.Session{
				ID:     uuid.MustParse(sessionID),
				Status: "CLOSED",
			},
			wantErr: true,
		},
		{
			name: "repository close error",
			session: &models.Session{
				ID:     uuid.MustParse(sessionID),
				Status: "ACTIVE",
			},
			closeErr: errors.New("close error"),
			wantErr:  true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &fakeSessionRepository{
				session:  test.session,
				getErr:   test.getErr,
				closeErr: test.closeErr,
			}

			service := NewSessionService(repo, nil, nil)

			id := sessionID
			if test.name == "invalid UUID" {
				id = "wrong"
			}

			err := service.CloseSession(context.Background(), id)

			if test.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !repo.closed {
				t.Fatal("session was not closed")
			}
		})
	}
}

func TestSessionStartedAtIsSet(t *testing.T) {
	repo := &fakeSessionRepository{}

	service := NewSessionService(repo, nil, nil)

	session, err := service.CreateSession(
		context.Background(),
		"A123BC",
		uuid.New().String(),
		uuid.New().String(),
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if session.StartedAt.IsZero() {
		t.Fatal("expected StartedAt to be set")
	}

	if session.StartedAt.Location() != time.UTC {
		t.Errorf("expected UTC timezone, got %v", session.StartedAt.Location())
	}
}
