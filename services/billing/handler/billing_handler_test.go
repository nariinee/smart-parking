package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"smart-parking/services/billing/service"
	"smart-parking/shared/models"
	proto "smart-parking/shared/proto"

	"github.com/google/uuid"
)

type fakeBillingRepository struct {
	createErr error
	invoice   *models.Invoice
	updateErr error
}

func (f *fakeBillingRepository) CreateInvoice(
	ctx context.Context,
	invoice *models.Invoice,
) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.invoice = invoice
	return nil
}

func (f *fakeBillingRepository) GetInvoiceByID(
	ctx context.Context,
	invoiceID string,
) (*models.Invoice, error) {
	if f.invoice == nil {
		return nil, errors.New("invoice not found")
	}
	return f.invoice, nil
}

func (f *fakeBillingRepository) UpdatePaymentStatus(
	ctx context.Context,
	invoiceID string,
	status string,
) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	if f.invoice != nil {
		f.invoice.PaymentStatus = status
	}
	return nil
}

type fakeSessionClient struct {
	getInfoErr error
	closeErr   error
}

func (f *fakeSessionClient) GetSessionInfo(
	ctx context.Context,
	sessionID string,
) (*proto.GetSessionInfoResponse, error) {
	if f.getInfoErr != nil {
		return nil, f.getInfoErr
	}

	return &proto.GetSessionInfoResponse{
		StartedAt:    time.Now().Add(-time.Hour).UTC().Format(time.RFC3339),
		PricePerHour: 100,
	}, nil
}

func (f *fakeSessionClient) CloseSession(
	ctx context.Context,
	sessionID string,
) error {
	return f.closeErr
}

func createBillingTestHandler(
	repo *fakeBillingRepository,
	client *fakeSessionClient,
) *BillingHandler {
	billingService := service.NewBillingService(repo, client)
	return NewBillingHandler(billingService)
}

func TestCreateInvoiceHandler(t *testing.T) {
	sessionID := uuid.New().String()

	tests := []struct {
		name           string
		method         string
		body           string
		clientError    error
		repoError      error
		expectedStatus int
	}{
		{
			name:           "successful creation",
			method:         http.MethodPost,
			body:           `{"session_id":"` + sessionID + `"}`,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "method not allowed",
			method:         http.MethodGet,
			body:           `{}`,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "invalid JSON",
			method:         http.MethodPost,
			body:           `{invalid}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "unknown JSON field",
			method:         http.MethodPost,
			body:           `{"session_id":"` + sessionID + `","unknown":"value"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid session UUID",
			method:         http.MethodPost,
			body:           `{"session_id":"invalid"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "session service error",
			method:         http.MethodPost,
			body:           `{"session_id":"` + sessionID + `"}`,
			clientError:    errors.New("session service unavailable"),
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "repository error",
			method:         http.MethodPost,
			body:           `{"session_id":"` + sessionID + `"}`,
			repoError:      errors.New("database unavailable"),
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeBillingRepository{
				createErr: tt.repoError,
			}
			client := &fakeSessionClient{
				getInfoErr: tt.clientError,
			}

			handler := createBillingTestHandler(repo, client)

			request := httptest.NewRequest(
				tt.method,
				"/api/v1/invoices",
				strings.NewReader(tt.body),
			)
			recorder := httptest.NewRecorder()

			handler.CreateInvoice(recorder, request)

			if recorder.Code != tt.expectedStatus {
				t.Errorf(
					"expected status %d, got %d; body: %s",
					tt.expectedStatus,
					recorder.Code,
					recorder.Body.String(),
				)
			}

			if tt.expectedStatus == http.StatusCreated {
				if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json" {
					t.Errorf("expected application/json, got %q", contentType)
				}

				var invoice models.Invoice
				if err := json.Unmarshal(recorder.Body.Bytes(), &invoice); err != nil {
					t.Errorf("invalid JSON response: %v", err)
				}
			}
		})
	}
}

func TestPayInvoiceHandler(t *testing.T) {
	invoiceID := uuid.New()
	sessionID := uuid.New()

	tests := []struct {
		name           string
		method         string
		body           string
		repoInvoice    *models.Invoice
		closeError     error
		updateError    error
		expectedStatus int
	}{
		{
			name:   "successful payment",
			method: http.MethodPost,
			body:   `{"invoice_id":"` + invoiceID.String() + `"}`,
			repoInvoice: &models.Invoice{
				ID:              invoiceID,
				SessionID:       sessionID,
				DurationMinutes: 60,
				Amount:          100,
				PaymentStatus:   "PENDING",
				CreatedAt:       time.Now(),
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "method not allowed",
			method:         http.MethodGet,
			body:           `{}`,
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "invalid JSON",
			method:         http.MethodPost,
			body:           `{invalid}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "unknown JSON field",
			method:         http.MethodPost,
			body:           `{"invoice_id":"` + invoiceID.String() + `","unknown":"value"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid invoice UUID",
			method:         http.MethodPost,
			body:           `{"invoice_id":"invalid"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invoice not found",
			method:         http.MethodPost,
			body:           `{"invoice_id":"` + invoiceID.String() + `"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "session close error",
			method: http.MethodPost,
			body:   `{"invoice_id":"` + invoiceID.String() + `"}`,
			repoInvoice: &models.Invoice{
				ID:              invoiceID,
				SessionID:       sessionID,
				DurationMinutes: 60,
				Amount:          100,
				PaymentStatus:   "PENDING",
			},
			closeError:     errors.New("session service error"),
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "payment status update error",
			method: http.MethodPost,
			body:   `{"invoice_id":"` + invoiceID.String() + `"}`,
			repoInvoice: &models.Invoice{
				ID:              invoiceID,
				SessionID:       sessionID,
				DurationMinutes: 60,
				Amount:          100,
				PaymentStatus:   "PENDING",
			},
			updateError:    errors.New("database update error"),
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeBillingRepository{
				invoice:   tt.repoInvoice,
				updateErr: tt.updateError,
			}
			client := &fakeSessionClient{
				closeErr: tt.closeError,
			}

			handler := createBillingTestHandler(repo, client)

			request := httptest.NewRequest(
				tt.method,
				"/api/v1/invoices/pay",
				strings.NewReader(tt.body),
			)
			recorder := httptest.NewRecorder()

			handler.PayInvoice(recorder, request)

			if recorder.Code != tt.expectedStatus {
				t.Errorf(
					"expected status %d, got %d; body: %s",
					tt.expectedStatus,
					recorder.Code,
					recorder.Body.String(),
				)
			}

			if tt.expectedStatus == http.StatusOK {
				var response map[string]string
				if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
					t.Fatalf("invalid JSON response: %v", err)
				}

				if response["status"] != "PAID" {
					t.Errorf("expected PAID, got %s", response["status"])
				}
				if response["message"] != "Payment successful" {
					t.Errorf("unexpected message: %s", response["message"])
				}
			}
		})
	}
}
