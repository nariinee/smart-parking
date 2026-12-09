package service

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"

	"smart-parking/shared/models"
	"smart-parking/shared/proto"
)

var ErrInvalidParkingTime = errors.New("invalid parking time")
var ErrInvalidPrice = errors.New("invalid hourly price")

type BillingRepository interface {
	CreateInvoice(ctx context.Context, invoice *models.Invoice) error
	GetInvoiceByID(ctx context.Context, invoiceID string) (*models.Invoice, error)
	UpdatePaymentStatus(ctx context.Context, invoiceID string, status string) error
}

type SessionServiceClient interface {
	GetSessionInfo(ctx context.Context, sessionID string) (*proto.GetSessionInfoResponse, error)
	CloseSession(ctx context.Context, sessionID string) error
}

type BillingService struct {
	Repository    BillingRepository
	SessionClient SessionServiceClient
}

func NewBillingService(repo BillingRepository, client SessionServiceClient) *BillingService {
	return &BillingService{
		Repository:    repo,
		SessionClient: client,
	}
}

// CalculateAmount рассчитывает стоимость парковки.
func (s *BillingService) CalculateAmount(
	startedAt time.Time,
	endedAt time.Time,
	pricePerHour float64,
) (int, float64, error) {

	if endedAt.Before(startedAt) {
		return 0, 0, ErrInvalidParkingTime
	}

	if pricePerHour <= 0 ||
		math.IsNaN(pricePerHour) ||
		math.IsInf(pricePerHour, 0) {
		return 0, 0, ErrInvalidPrice
	}

	duration := endedAt.Sub(startedAt)
	durationMinutes := int(math.Ceil(duration.Minutes()))

	if durationMinutes == 0 {
		durationMinutes = 1
	}

	amount := math.Ceil(
		float64(durationMinutes)/60*pricePerHour*100,
	) / 100

	return durationMinutes, amount, nil
}

// CreateInvoice создаёт счёт за парковку.
func (s *BillingService) CreateInvoice(
	ctx context.Context,
	sessionID string,
) (*models.Invoice, error) {

	if _, err := uuid.Parse(sessionID); err != nil {
		return nil, errors.New("invalid session ID")
	}

	// Получаем информацию о парковочной сессии через gRPC.
	sessionInfo, err := s.SessionClient.GetSessionInfo(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// Преобразуем время начала парковки.
	startedAt, err := time.Parse(time.RFC3339, sessionInfo.GetStartedAt())
	if err != nil {
		return nil, err
	}

	// Получаем текущее время как время окончания парковки.
	endedAt := time.Now()

	// Рассчитываем стоимость.
	duration, amount, err := s.CalculateAmount(
		startedAt,
		endedAt,
		sessionInfo.GetPricePerHour(),
	)
	if err != nil {
		return nil, err
	}

	// Создаём счёт.
	invoice := &models.Invoice{
		SessionID:       uuid.MustParse(sessionID),
		DurationMinutes: duration,
		Amount:          amount,
		PaymentStatus:   "PENDING",
	}

	// Сохраняем счёт в PostgreSQL.
	if err := s.Repository.CreateInvoice(ctx, invoice); err != nil {
		return nil, err
	}

	return invoice, nil
}

func (s *BillingService) PayInvoice(ctx context.Context, invoiceID string) error {
	// Проверяем формат ID счёта.
	if _, err := uuid.Parse(invoiceID); err != nil {
		return errors.New("invalid invoice ID")
	}

	// Находим счёт в базе данных.
	invoice, err := s.Repository.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		return err
	}

	// Проверяем, не был ли счёт уже оплачен.
	if invoice.PaymentStatus == "PAID" {
		return errors.New("invoice is already paid")
	}

	// Закрываем парковочную сессию через gRPC.
	if err := s.SessionClient.CloseSession(ctx, invoice.SessionID.String()); err != nil {
		return err
	}

	// Меняем статус счёта на PAID.
	if err := s.Repository.UpdatePaymentStatus(ctx, invoiceID, "PAID"); err != nil {
		return err
	}

	return nil
}
