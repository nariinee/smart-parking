package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"smart-parking/services/session/repository"
	"smart-parking/services/session/service"
	"smart-parking/shared/models"

	"github.com/google/uuid"
)

// fakeSessionRepository имитирует работу PostgreSQL.
type fakeSessionRepository struct {
	createErr error
}

func (f *fakeSessionRepository) Create(
	ctx context.Context,
	session *models.Session,
) error {
	return f.createErr
}

func (f *fakeSessionRepository) GetByID(
	ctx context.Context,
	sessionID string,
) (*models.Session, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeSessionRepository) GetPricePerHour(
	ctx context.Context,
	tariffID string,
) (float64, error) {
	return 100, nil
}

func (f *fakeSessionRepository) CloseSession(
	ctx context.Context,
	sessionID string,
) error {
	return nil
}

// createTestHandler создаёт обработчик с тестовым репозиторием.
func createTestHandler(repo *fakeSessionRepository) *SessionHandler {
	sessionService := service.NewSessionService(repo, nil, nil)
	return NewSessionHandler(sessionService)
}

func TestCreateSessionHandler(t *testing.T) {
	zoneID := uuid.New().String()
	tariffID := uuid.New().String()

	tests := []struct {
		name           string
		method         string
		body           string
		repoError      error
		expectedStatus int
	}{
		{
			name:   "successful creation",
			method: http.MethodPost,
			body: `{
				"car_number": "A123BC",
				"zone_id": "` + zoneID + `",
				"tariff_id": "` + tariffID + `"
			}`,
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
			body:           `{invalid json}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "unknown JSON field",
			method: http.MethodPost,
			body: `{
				"car_number": "A123BC",
				"zone_id": "` + zoneID + `",
				"tariff_id": "` + tariffID + `",
				"unknown": "value"
			}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "invalid car number",
			method: http.MethodPost,
			body: `{
				"car_number": "A",
				"zone_id": "` + zoneID + `",
				"tariff_id": "` + tariffID + `"
			}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "invalid zone UUID",
			method: http.MethodPost,
			body: `{
				"car_number": "A123BC",
				"zone_id": "invalid",
				"tariff_id": "` + tariffID + `"
			}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "active session already exists",
			method: http.MethodPost,
			body: `{
				"car_number": "A123BC",
				"zone_id": "` + zoneID + `",
				"tariff_id": "` + tariffID + `"
			}`,
			repoError:      repository.ErrActiveSessionExists,
			expectedStatus: http.StatusConflict,
		},
		{
			name:   "tariff not found",
			method: http.MethodPost,
			body: `{
				"car_number": "A123BC",
				"zone_id": "` + zoneID + `",
				"tariff_id": "` + tariffID + `"
			}`,
			repoError:      repository.ErrTariffNotFound,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "internal server error",
			method: http.MethodPost,
			body: `{
				"car_number": "A123BC",
				"zone_id": "` + zoneID + `",
				"tariff_id": "` + tariffID + `"
			}`,
			repoError:      errors.New("database unavailable"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeSessionRepository{
				createErr: tt.repoError,
			}

			handler := createTestHandler(repo)

			request := httptest.NewRequest(
				tt.method,
				"/api/v1/sessions",
				strings.NewReader(tt.body),
			)

			recorder := httptest.NewRecorder()

			handler.CreateSession(recorder, request)

			if recorder.Code != tt.expectedStatus {
				t.Errorf(
					"expected status %d, got %d; body: %s",
					tt.expectedStatus,
					recorder.Code,
					recorder.Body.String(),
				)
			}

			if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json" {
				t.Errorf("expected application/json, got %q", contentType)
			}

			if !json.Valid(bytes.TrimSpace(recorder.Body.Bytes())) {
				t.Errorf("response is not valid JSON: %s", recorder.Body.String())
			}
		})
	}
}

func TestCreateSessionHandlerResponse(t *testing.T) {
	repo := &fakeSessionRepository{}

	handler := createTestHandler(repo)

	zoneID := uuid.New().String()
	tariffID := uuid.New().String()

	body := `{
		"car_number": "A123BC",
		"zone_id": "` + zoneID + `",
		"tariff_id": "` + tariffID + `"
	}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/sessions",
		strings.NewReader(body),
	)

	recorder := httptest.NewRecorder()

	handler.CreateSession(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", recorder.Code)
	}

	var response models.Session

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.CarNumber != "A123BC" {
		t.Errorf("expected car number A123BC, got %s", response.CarNumber)
	}

	if response.Status != "ACTIVE" {
		t.Errorf("expected status ACTIVE, got %s", response.Status)
	}

	if response.ID == uuid.Nil {
		t.Error("expected generated session ID")
	}
}

func TestCreateSessionHandlerLargeBody(t *testing.T) {
	handler := createTestHandler(&fakeSessionRepository{})

	largeBody := `{"car_number":"` + strings.Repeat("A", 2<<20) + `"}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/sessions",
		strings.NewReader(largeBody),
	)

	recorder := httptest.NewRecorder()

	handler.CreateSession(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf(
			"expected status 400 for oversized body, got %d",
			recorder.Code,
		)
	}
}
