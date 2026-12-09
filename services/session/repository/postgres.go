package repository

import (
	"context"
	"errors"
	"fmt"

	"smart-parking/shared/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrActiveSessionExists = errors.New(
		"car already has an active parking session",
	)

	ErrTariffNotFound = errors.New(
		"tariff does not exist",
	)
)

// SessionRepository описывает операции с парковочными сессиями.
type SessionRepository interface {
	Create(
		ctx context.Context,
		session *models.Session,
	) error
}

// postgresDB описывает операции PostgreSQL, используемые репозиторием.
type postgresDB interface {
	Ping(ctx context.Context) error
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// PostgresRepository работает с PostgreSQL.
type PostgresRepository struct {
	DB postgresDB
}

// NewPostgresRepository создаёт репозиторий.
func NewPostgresRepository(
	db *pgxpool.Pool,
) *PostgresRepository {
	return &PostgresRepository{
		DB: db,
	}
}

// Ping проверяет соединение с базой данных.
func (r *PostgresRepository) Ping(ctx context.Context) error {
	return r.DB.Ping(ctx)
}

// Create сохраняет парковочную сессию.
func (r *PostgresRepository) Create(
	ctx context.Context,
	session *models.Session,
) error {
	query := `
        INSERT INTO parking_sessions (
            id,
            car_number,
            zone_id,
            tariff_id,
            started_at,
            status
        )
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id
    `

	err := r.DB.QueryRow(
		ctx,
		query,
		session.ID,
		session.CarNumber,
		session.ZoneID,
		session.TariffID,
		session.StartedAt,
		session.Status,
	).Scan(&session.ID)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				return ErrActiveSessionExists
			case "23503":
				return ErrTariffNotFound
			}
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("session was not created")
		}

		return err
	}

	return nil
}

// GetByID получает парковочную сессию по ID.
func (r *PostgresRepository) GetByID(
	ctx context.Context,
	sessionID string,
) (*models.Session, error) {
	query := `
        SELECT id, car_number, zone_id, tariff_id,
               started_at, ended_at, status
        FROM parking_sessions
        WHERE id = $1
    `

	var session models.Session

	err := r.DB.QueryRow(ctx, query, sessionID).Scan(
		&session.ID,
		&session.CarNumber,
		&session.ZoneID,
		&session.TariffID,
		&session.StartedAt,
		&session.EndedAt,
		&session.Status,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("parking session not found")
		}
		return nil, err
	}

	return &session, nil
}

// GetPricePerHour получает стоимость часа по активному тарифу.
func (r *PostgresRepository) GetPricePerHour(
	ctx context.Context,
	tariffID string,
) (float64, error) {
	var price float64

	query := `
        SELECT price_per_hour
        FROM tariffs
        WHERE id = $1 AND is_active = TRUE
    `

	err := r.DB.QueryRow(ctx, query, tariffID).Scan(&price)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, errors.New("active tariff not found")
		}
		return 0, err
	}

	return price, nil
}

// CloseSession закрывает активную парковочную сессию.
func (r *PostgresRepository) CloseSession(
	ctx context.Context,
	sessionID string,
) error {
	query := `
        UPDATE parking_sessions
        SET status = 'CLOSED',
            ended_at = NOW()
        WHERE id = $1 AND status = 'ACTIVE'
    `

	result, err := r.DB.Exec(ctx, query, sessionID)
	if err != nil {
		return fmt.Errorf("failed to close parking session: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.New("active parking session not found")
	}

	return nil
}
