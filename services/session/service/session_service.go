package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"smart-parking/services/session/repository"
	"smart-parking/shared/kafka"
	"smart-parking/shared/models"

	"github.com/google/uuid"
)

var (
	ErrInvalidCarNumber = errors.New(
		"invalid car number",
	)

	ErrInvalidUUID = errors.New(
		"invalid zone or tariff ID",
	)
)

// SessionRepository нужен сервису для сохранения данных.
type SessionRepository interface {
	Create(ctx context.Context, session *models.Session) error

	GetByID(
		ctx context.Context,
		sessionID string,
	) (*models.Session, error)

	GetPricePerHour(
		ctx context.Context,
		tariffID string,
	) (float64, error)

	CloseSession(
		ctx context.Context, sessionID string,
	) error
}

// SessionService содержит бизнес-логику парковки.
type SessionService struct {
	Repository      SessionRepository
	RedisRepository *repository.RedisRepository
	KafkaProducer   *kafka.Producer
}

// NewSessionService создаёт сервис.
func NewSessionService(
	repo SessionRepository,
	redisRepo *repository.RedisRepository,
	kafkaProducer *kafka.Producer,
) *SessionService {
	return &SessionService{
		Repository:      repo,
		RedisRepository: redisRepo,
		KafkaProducer:   kafkaProducer,
	}
}

// CreateSession регистрирует въезд автомобиля.
func (s *SessionService) CreateSession(
	ctx context.Context,
	carNumber string,
	zoneID string,
	tariffID string,
) (*models.Session, error) {

	carNumber = strings.ToUpper(
		strings.TrimSpace(carNumber),
	)

	// Проверяем номер автомобиля.
	validNumber := regexp.MustCompile(
		`^[A-ZА-ЯЁ0-9]{5,12}$`,
	)

	if !validNumber.MatchString(carNumber) {
		return nil, ErrInvalidCarNumber
	}

	// Проверяем ID зоны.
	parsedZoneID, err := uuid.Parse(zoneID)
	if err != nil {
		return nil, ErrInvalidUUID
	}

	// Проверяем ID тарифа.
	parsedTariffID, err := uuid.Parse(tariffID)
	if err != nil {
		return nil, ErrInvalidUUID
	}

	// Создаём парковочную сессию.
	session := &models.Session{
		ID:        uuid.New(),
		CarNumber: carNumber,
		ZoneID:    parsedZoneID,
		TariffID:  parsedTariffID,
		StartedAt: time.Now().UTC(),
		Status:    "ACTIVE",
	}

	// Сохраняем сессию в PostgreSQL.
	if err := s.Repository.Create(ctx, session); err != nil {
		if errors.Is(
			err,
			repository.ErrActiveSessionExists,
		) {
			return nil, repository.ErrActiveSessionExists
		}

		if errors.Is(
			err,
			repository.ErrTariffNotFound,
		) {
			return nil, repository.ErrTariffNotFound
		}

		return nil, err
	}

	if s.RedisRepository != nil {
		if err := s.RedisRepository.SaveSession(ctx, session); err != nil {
			return nil, fmt.Errorf("session created in PostgreSQL but failed to save in Redis: %w", err)
		}
	}
	if s.KafkaProducer != nil {
		event := models.ParkingStartedEvent{
			EventType: "parking.started",
			SessionID: session.ID.String(),
			CarNumber: session.CarNumber,
			ZoneID:    session.ZoneID.String(),
			TariffID:  session.TariffID.String(),
			StartedAt: session.StartedAt,
		}

		if err := s.KafkaProducer.Publish(ctx, event); err != nil {
			return nil, fmt.Errorf("session created but failed to publish Kafka event: %w", err)
		}
	}

	return session, nil
}

func (s *SessionService) GetSessionInfo(
	ctx context.Context,
	sessionID string,
) (*models.Session, float64, error) {
	session, err := s.Repository.GetByID(ctx, sessionID)
	if err != nil {
		return nil, 0, err
	}

	if session.Status != "ACTIVE" {
		return nil, 0, errors.New("parking session is not active")
	}

	price, err := s.Repository.GetPricePerHour(
		ctx,
		session.TariffID.String(),
	)
	if err != nil {
		return nil, 0, err
	}

	return session, price, nil
}

func (s *SessionService) CloseSession(ctx context.Context, sessionID string) error {
	if _, err := uuid.Parse(sessionID); err != nil {
		return ErrInvalidUUID
	}

	// Получаем данные сессии до её закрытия.
	session, err := s.Repository.GetByID(ctx, sessionID)
	if err != nil {
		return err
	}

	if session.Status != "ACTIVE" {
		return errors.New("parking session is not active")
	}

	// Закрываем сессию в PostgreSQL.
	if err := s.Repository.CloseSession(ctx, sessionID); err != nil {
		return err
	}

	// Удаляем активную сессию из Redis.
	if s.RedisRepository != nil {
		if err := s.RedisRepository.DeleteSession(ctx, sessionID); err != nil {
			return fmt.Errorf(
				"session closed in PostgreSQL but failed to delete it from Redis: %w",
				err,
			)
		}
	}

	// Публикуем событие о завершении парковки в Kafka.
	if s.KafkaProducer != nil {
		event := struct {
			EventType string    `json:"event_type"`
			SessionID string    `json:"session_id"`
			CarNumber string    `json:"car_number"`
			ZoneID    string    `json:"zone_id"`
			TariffID  string    `json:"tariff_id"`
			EndedAt   time.Time `json:"ended_at"`
		}{
			EventType: "parking.ended",
			SessionID: session.ID.String(),
			CarNumber: session.CarNumber,
			ZoneID:    session.ZoneID.String(),
			TariffID:  session.TariffID.String(),
			EndedAt:   time.Now().UTC(),
		}

		if err := s.KafkaProducer.Publish(ctx, event); err != nil {
			return fmt.Errorf(
				"session closed but failed to publish Kafka event: %w",
				err,
			)
		}
	}

	return nil
}
