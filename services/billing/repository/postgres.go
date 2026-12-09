package repository

import (
	"context"

	"smart-parking/shared/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// postgresDB описывает операции, необходимые репозиторию.
type postgresDB interface {
	Ping(ctx context.Context) error
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// PostgresRepository отвечает за работу billing-service с PostgreSQL.
type PostgresRepository struct {
	DB postgresDB
}

// NewPostgresRepository создаёт новый репозиторий.
func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		DB: db,
	}
}

// Ping проверяет соединение с базой данных.
func (r *PostgresRepository) Ping(ctx context.Context) error {
	return r.DB.Ping(ctx)
}

// CreateInvoice сохраняет счёт в PostgreSQL.
func (r *PostgresRepository) CreateInvoice(
	ctx context.Context,
	invoice *models.Invoice,
) error {
	query := `
        INSERT INTO invoices (
            session_id,
            duration_minutes,
            amount,
            payment_status
        )
        VALUES ($1, $2, $3, $4)
        RETURNING id, created_at
    `

	err := r.DB.QueryRow(
		ctx,
		query,
		invoice.SessionID,
		invoice.DurationMinutes,
		invoice.Amount,
		invoice.PaymentStatus,
	).Scan(
		&invoice.ID,
		&invoice.CreatedAt,
	)

	return err
}

// GetInvoiceByID получает счёт по ID.
func (r *PostgresRepository) GetInvoiceByID(
	ctx context.Context,
	invoiceID string,
) (*models.Invoice, error) {
	query := `
        SELECT id, session_id, duration_minutes, amount, payment_status, created_at
        FROM invoices
        WHERE id = $1
    `

	invoice := &models.Invoice{}

	err := r.DB.QueryRow(ctx, query, invoiceID).Scan(
		&invoice.ID,
		&invoice.SessionID,
		&invoice.DurationMinutes,
		&invoice.Amount,
		&invoice.PaymentStatus,
		&invoice.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return invoice, nil
}

// UpdatePaymentStatus обновляет статус оплаты счёта.
func (r *PostgresRepository) UpdatePaymentStatus(
	ctx context.Context,
	invoiceID string,
	status string,
) error {
	query := `
        UPDATE invoices
        SET payment_status = $1
        WHERE id = $2
    `

	_, err := r.DB.Exec(ctx, query, status, invoiceID)
	return err
}
