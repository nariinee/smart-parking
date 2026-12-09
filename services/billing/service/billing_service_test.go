package service

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"math"
	"testing"
	"time"

	"smart-parking/shared/models"
	proto "smart-parking/shared/proto"
)

type fakeBillingRepository struct {
	invoice       *models.Invoice
	createErr     error
	getErr        error
	updateErr     error
	updatedStatus string
}

func (f *fakeBillingRepository) CreateInvoice(ctx context.Context, invoice *models.Invoice) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.invoice = invoice
	return nil
}

func (f *fakeBillingRepository) GetInvoiceByID(ctx context.Context, invoiceID string) (*models.Invoice, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.invoice, nil
}

func (f *fakeBillingRepository) UpdatePaymentStatus(ctx context.Context, invoiceID string, status string) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	f.updatedStatus = status
	return nil
}

type fakeSessionClient struct {
	sessionInfo *proto.GetSessionInfoResponse
	getErr      error
	closeErr    error
	closedID    string
}

func (f *fakeSessionClient) GetSessionInfo(ctx context.Context, sessionID string) (*proto.GetSessionInfoResponse, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.sessionInfo, nil
}

func (f *fakeSessionClient) CloseSession(ctx context.Context, sessionID string) error {
	f.closedID = sessionID
	return f.closeErr
}

func TestCalculateAmount(t *testing.T) {
	service := &BillingService{}

	tests := []struct {
		name            string
		duration        time.Duration
		pricePerHour    float64
		expectedMinutes int
		expectedAmount  float64
		expectedError   error
	}{
		{
			name:            "one minute",
			duration:        time.Minute,
			pricePerHour:    100,
			expectedMinutes: 1,
			expectedAmount:  1.67,
		},
		{
			name:            "one hour",
			duration:        time.Hour,
			pricePerHour:    100,
			expectedMinutes: 60,
			expectedAmount:  100,
		},
		{
			name:            "one hour and one minute",
			duration:        61 * time.Minute,
			pricePerHour:    100,
			expectedMinutes: 61,
			expectedAmount:  101.67,
		},
		{
			name:            "less than one minute",
			duration:        30 * time.Second,
			pricePerHour:    100,
			expectedMinutes: 1,
			expectedAmount:  1.67,
		},
		{
			name:          "invalid parking time",
			duration:      -time.Minute,
			pricePerHour:  100,
			expectedError: ErrInvalidParkingTime,
		},

		{
			name:          "zero hourly price",
			duration:      time.Hour,
			pricePerHour:  0,
			expectedError: ErrInvalidPrice,
		},
		{
			name:          "negative hourly price",
			duration:      time.Hour,
			pricePerHour:  -100,
			expectedError: ErrInvalidPrice,
		},
		{
			name:          "infinite hourly price",
			duration:      time.Hour,
			pricePerHour:  math.Inf(1),
			expectedError: ErrInvalidPrice,
		},
	}

	startedAt := time.Date(
		2026, time.December, 3,
		10, 0, 0, 0,
		time.UTC,
	)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			endedAt := startedAt.Add(test.duration)

			minutes, amount, err := service.CalculateAmount(
				startedAt,
				endedAt,
				test.pricePerHour,
			)

			if test.expectedError != nil {
				if !errors.Is(err, test.expectedError) {
					t.Fatalf(
						"expected error %v, got %v",
						test.expectedError,
						err,
					)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if minutes != test.expectedMinutes {
				t.Errorf(
					"expected %d minutes, got %d",
					test.expectedMinutes,
					minutes,
				)
			}

			if math.Abs(amount-test.expectedAmount) > 0.001 {
				t.Errorf(
					"expected amount %.2f, got %.2f",
					test.expectedAmount,
					amount,
				)
			}
		})
	}
}

func TestCreateInvoice(t *testing.T) {
	sessionID := uuid.New().String()

	tests := []struct {
		name       string
		sessionID  string
		session    *proto.GetSessionInfoResponse
		sessionErr error
		createErr  error
		wantErr    bool
	}{
		{
			name:      "successful invoice creation",
			sessionID: sessionID,
			session: &proto.GetSessionInfoResponse{
				StartedAt:    time.Now().Add(-time.Hour).Format(time.RFC3339),
				PricePerHour: 100,
			},
		},
		{
			name:      "invalid session UUID",
			sessionID: "invalid-uuid",
			wantErr:   true,
		},
		{
			name:       "session service error",
			sessionID:  sessionID,
			sessionErr: errors.New("gRPC error"),
			wantErr:    true,
		},
		{
			name:      "invalid start time",
			sessionID: sessionID,
			session: &proto.GetSessionInfoResponse{
				StartedAt:    "invalid-date",
				PricePerHour: 100,
			},
			wantErr: true,
		},
		{
			name:      "repository error",
			sessionID: sessionID,
			session: &proto.GetSessionInfoResponse{
				StartedAt:    time.Now().Add(-time.Hour).Format(time.RFC3339),
				PricePerHour: 100,
			},
			createErr: errors.New("database error"),
			wantErr:   true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &fakeBillingRepository{
				createErr: test.createErr,
			}

			client := &fakeSessionClient{
				sessionInfo: test.session,
				getErr:      test.sessionErr,
			}

			service := NewBillingService(repo, client)

			invoice, err := service.CreateInvoice(
				context.Background(),
				test.sessionID,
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

			if invoice == nil {
				t.Fatal("expected invoice, got nil")
			}

			if invoice.PaymentStatus != "PENDING" {
				t.Errorf("expected PENDING status, got %s", invoice.PaymentStatus)
			}

			if invoice.Amount <= 0 {
				t.Errorf("expected positive amount, got %f", invoice.Amount)
			}

			if repo.invoice == nil {
				t.Fatal("invoice was not saved in repository")
			}
		})
	}
}

func TestPayInvoice(t *testing.T) {
	invoiceID := uuid.New()
	sessionID := uuid.New()

	tests := []struct {
		name       string
		invoiceID  string
		invoice    *models.Invoice
		getErr     error
		closeErr   error
		updateErr  error
		wantErr    bool
		wantStatus string
	}{
		{
			name:      "successful payment",
			invoiceID: invoiceID.String(),
			invoice: &models.Invoice{
				ID:            invoiceID,
				SessionID:     sessionID,
				PaymentStatus: "PENDING",
			},
			wantStatus: "PAID",
		},
		{
			name:      "invalid invoice UUID",
			invoiceID: "invalid-uuid",
			wantErr:   true,
		},
		{
			name:      "repository error",
			invoiceID: invoiceID.String(),
			getErr:    errors.New("database error"),
			wantErr:   true,
		},
		{
			name:      "invoice already paid",
			invoiceID: invoiceID.String(),
			invoice: &models.Invoice{
				ID:            invoiceID,
				SessionID:     sessionID,
				PaymentStatus: "PAID",
			},
			wantErr: true,
		},
		{
			name:      "session closing error",
			invoiceID: invoiceID.String(),
			invoice: &models.Invoice{
				ID:            invoiceID,
				SessionID:     sessionID,
				PaymentStatus: "PENDING",
			},
			closeErr: errors.New("gRPC close error"),
			wantErr:  true,
		},
		{
			name:      "payment status update error",
			invoiceID: invoiceID.String(),
			invoice: &models.Invoice{
				ID:            invoiceID,
				SessionID:     sessionID,
				PaymentStatus: "PENDING",
			},
			updateErr: errors.New("database update error"),
			wantErr:   true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &fakeBillingRepository{
				invoice:   test.invoice,
				getErr:    test.getErr,
				updateErr: test.updateErr,
			}

			client := &fakeSessionClient{
				closeErr: test.closeErr,
			}

			service := NewBillingService(repo, client)

			err := service.PayInvoice(
				context.Background(),
				test.invoiceID,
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

			if repo.updatedStatus != test.wantStatus {
				t.Errorf(
					"expected status %s, got %s",
					test.wantStatus,
					repo.updatedStatus,
				)
			}

			if client.closedID != sessionID.String() {
				t.Errorf(
					"expected closed session %s, got %s",
					sessionID.String(),
					client.closedID,
				)
			}
		})
	}
}
