package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"smart-parking/internal/session/repository"
	"smart-parking/internal/session/service"
)

type SessionHandler struct {
	Service *service.SessionService
}

func NewSessionHandler(
	sessionService *service.SessionService,
) *SessionHandler {
	return &SessionHandler{
		Service: sessionService,
	}
}

// CreateSession обрабатывает запрос на въезд автомобиля.
func (h *SessionHandler) CreateSession(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	// Ограничиваем размер входящего JSON.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var request struct {
		CarNumber string `json:"car_number"`
		ZoneID    string `json:"zone_id"`
		TariffID  string `json:"tariff_id"`
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid JSON request",
		})
		return
	}

	ctx, cancel := context.WithTimeout(
		r.Context(),
		5*time.Second,
	)
	defer cancel()

	session, err := h.Service.CreateSession(
		ctx,
		request.CarNumber,
		request.ZoneID,
		request.TariffID,
	)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCarNumber),
			errors.Is(err, service.ErrInvalidUUID):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})

		case errors.Is(err, repository.ErrActiveSessionExists):
			writeJSON(w, http.StatusConflict, map[string]string{
				"error": err.Error(),
			})

		case errors.Is(err, repository.ErrTariffNotFound):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})

		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		}

		return
	}

	writeJSON(w, http.StatusCreated, session)
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	data interface{},
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
