package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"smart-parking/shared/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type fakePostgresDB struct {
	pingError  error
	queryError error
	execError  error
	row        pgx.Row
	lastQuery  string
	lastArgs   []any
}

func (f *fakePostgresDB) Ping(ctx context.Context) error {
	return f.pingError
}

func (f *fakePostgresDB) QueryRow(
	ctx context.Context,
	query string,
	args ...any,
) pgx.Row {
	f.lastQuery = query
	f.lastArgs = args
	return f.row
}

func (f *fakePostgresDB) Exec(
	ctx context.Context,
	query string,
	args ...any,
) (pgconn.CommandTag, error) {
	f.lastQuery = query
	f.lastArgs = args
	return pgconn.NewCommandTag("UPDATE 1"), f.execError
}

type fakeRow struct {
	values []any
	err    error
}

func (f *fakeRow) Scan(dest ...any) error {
	if f.err != nil {
		return f.err
	}

	if len(dest) != len(f.values) {
		return errors.New("unexpected number of scan destinations")
	}

	for i, value := range f.values {
		switch target := dest[i].(type) {
		case *uuid.UUID:
			*target = value.(uuid.UUID)
		case *time.Time:
			*target = value.(time.Time)
		case *int:
			*target = value.(int)
		case *float64:
			*target = value.(float64)
		case *string:
			*target = value.(string)
		default:
			return errors.New("unsupported scan destination")
		}
	}

	return nil
}

func newFakeInvoice() *models.Invoice {
	return &models.Invoice{
		ID:              uuid.New(),
		SessionID:       uuid.New(),
		DurationMinutes: 60,
		Amount:          100,
		PaymentStatus:   "PENDING",
		CreatedAt:       time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC),
	}
}

func TestNewPostgresRepository(t *testing.T) {
	db := &fakePostgresDB{}
	repo := &PostgresRepository{DB: db}

	if repo.DB == nil {
		t.Fatal("expected database connection")
	}
}

func TestPing(t *testing.T) {
	tests := []struct {
		name    string
		pingErr error
		wantErr bool
	}{
		{name: "success"},
		{
			name:    "database error",
			pingErr: errors.New("database unavailable"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakePostgresDB{pingError: tt.pingErr}
			repo := &PostgresRepository{DB: db}

			err := repo.Ping(context.Background())

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestCreateInvoice(t *testing.T) {
	invoice := newFakeInvoice()

	tests := []struct {
		name    string
		rowErr  error
		wantErr bool
	}{
		{name: "success"},
		{
			name:    "database error",
			rowErr:  errors.New("insert failed"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expectedID := uuid.New()
			expectedTime := time.Now().UTC()

			db := &fakePostgresDB{
				row: &fakeRow{
					values: []any{expectedID, expectedTime},
					err:    tt.rowErr,
				},
			}

			repo := &PostgresRepository{DB: db}
			testInvoice := *invoice

			err := repo.CreateInvoice(context.Background(), &testInvoice)

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr {
				return
			}

			if testInvoice.ID != expectedID {
				t.Errorf("unexpected invoice ID: %v", testInvoice.ID)
			}

			if !testInvoice.CreatedAt.Equal(expectedTime) {
				t.Errorf("unexpected creation time: %v", testInvoice.CreatedAt)
			}

			if len(db.lastArgs) != 4 {
				t.Fatalf("expected 4 SQL arguments, got %d", len(db.lastArgs))
			}
		})
	}
}

func TestGetInvoiceByID(t *testing.T) {
	expected := newFakeInvoice()

	tests := []struct {
		name    string
		rowErr  error
		wantErr bool
	}{
		{name: "success"},
		{
			name:    "invoice not found",
			rowErr:  errors.New("no rows"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakePostgresDB{
				row: &fakeRow{
					values: []any{
						expected.ID,
						expected.SessionID,
						expected.DurationMinutes,
						expected.Amount,
						expected.PaymentStatus,
						expected.CreatedAt,
					},
					err: tt.rowErr,
				},
			}

			repo := &PostgresRepository{DB: db}

			invoice, err := repo.GetInvoiceByID(
				context.Background(),
				expected.ID.String(),
			)

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr {
				if invoice != nil {
					t.Error("expected nil invoice on error")
				}
				return
			}

			if invoice.ID != expected.ID {
				t.Errorf("unexpected ID: %v", invoice.ID)
			}

			if invoice.SessionID != expected.SessionID {
				t.Errorf("unexpected session ID: %v", invoice.SessionID)
			}

			if invoice.DurationMinutes != expected.DurationMinutes {
				t.Errorf("unexpected duration: %d", invoice.DurationMinutes)
			}

			if invoice.Amount != expected.Amount {
				t.Errorf("unexpected amount: %v", invoice.Amount)
			}

			if invoice.PaymentStatus != expected.PaymentStatus {
				t.Errorf("unexpected status: %s", invoice.PaymentStatus)
			}

			if !invoice.CreatedAt.Equal(expected.CreatedAt) {
				t.Errorf("unexpected creation time: %v", invoice.CreatedAt)
			}
		})
	}
}

func TestUpdatePaymentStatus(t *testing.T) {
	tests := []struct {
		name    string
		execErr error
		wantErr bool
	}{
		{name: "success"},
		{
			name:    "database error",
			execErr: errors.New("update failed"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakePostgresDB{execError: tt.execErr}
			repo := &PostgresRepository{DB: db}

			invoiceID := uuid.New().String()

			err := repo.UpdatePaymentStatus(
				context.Background(),
				invoiceID,
				"PAID",
			)

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if len(db.lastArgs) != 2 {
				t.Fatalf("expected 2 SQL arguments, got %d", len(db.lastArgs))
			}

			if db.lastArgs[0] != "PAID" {
				t.Errorf("expected PAID status, got %v", db.lastArgs[0])
			}

			if db.lastArgs[1] != invoiceID {
				t.Errorf("unexpected invoice ID argument: %v", db.lastArgs[1])
			}
		})
	}
}
