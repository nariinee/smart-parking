package repository

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"smart-parking/pkg/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type fakeSessionDB struct {
	pingError error
	queryRow  pgx.Row
	queryErr  error
	execError error
	rows      int64
	lastQuery string
	lastArgs  []any
}

func (f *fakeSessionDB) Ping(ctx context.Context) error {
	return f.pingError
}

func (f *fakeSessionDB) QueryRow(
	ctx context.Context,
	query string,
	args ...any,
) pgx.Row {
	f.lastQuery = query
	f.lastArgs = args

	if f.queryRow != nil {
		return f.queryRow
	}

	return &fakeSessionRow{err: f.queryErr}
}

func (f *fakeSessionDB) Exec(
	ctx context.Context,
	query string,
	args ...any,
) (pgconn.CommandTag, error) {
	f.lastQuery = query
	f.lastArgs = args

	tag := pgconn.NewCommandTag(fmt.Sprintf("UPDATE %d", f.rows))
	return tag, f.execError
}

type fakeSessionRow struct {
	values []any
	err    error
}

func (f *fakeSessionRow) Scan(dest ...any) error {
	if f.err != nil {
		return f.err
	}

	if len(dest) != len(f.values) {
		return fmt.Errorf(
			"expected %d scan destinations, got %d",
			len(f.values),
			len(dest),
		)
	}

	for i, value := range f.values {
		target := reflect.ValueOf(dest[i])

		if target.Kind() != reflect.Ptr || target.IsNil() {
			return errors.New("scan destination must be a non-nil pointer")
		}

		target = target.Elem()

		if value == nil {
			target.Set(reflect.Zero(target.Type()))
			continue
		}

		source := reflect.ValueOf(value)

		if !source.Type().AssignableTo(target.Type()) {
			return fmt.Errorf(
				"cannot assign %v to %v",
				source.Type(),
				target.Type(),
			)
		}

		target.Set(source)
	}

	return nil
}

func newTestSession() *models.Session {
	return &models.Session{
		ID:        uuid.New(),
		CarNumber: "A123BC",
		ZoneID:    uuid.New(),
		TariffID:  uuid.New(),
		StartedAt: time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC),
		Status:    "ACTIVE",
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
			db := &fakeSessionDB{pingError: tt.pingErr}
			repo := &PostgresRepository{DB: db}

			err := repo.Ping(context.Background())

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name    string
		rowErr  error
		wantErr error
	}{
		{name: "success"},
		{
			name:    "active session already exists",
			rowErr:  &pgconn.PgError{Code: "23505"},
			wantErr: ErrActiveSessionExists,
		},
		{
			name:    "tariff does not exist",
			rowErr:  &pgconn.PgError{Code: "23503"},
			wantErr: ErrTariffNotFound,
		},
		{
			name:    "no rows returned",
			rowErr:  pgx.ErrNoRows,
			wantErr: errors.New("session was not created"),
		},
		{
			name:    "database error",
			rowErr:  errors.New("database failure"),
			wantErr: errors.New("database failure"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session := newTestSession()
			expectedID := session.ID

			db := &fakeSessionDB{
				queryRow: &fakeSessionRow{
					values: []any{expectedID},
					err:    tt.rowErr,
				},
			}

			repo := &PostgresRepository{DB: db}
			err := repo.Create(context.Background(), session)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if tt.name == "active session already exists" ||
					tt.name == "tariff does not exist" {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("expected %v, got %v", tt.wantErr, err)
					}
				}

				if tt.name == "no rows returned" &&
					!strings.Contains(err.Error(), "session was not created") {
					t.Errorf("unexpected error: %v", err)
				}

				if tt.name == "database error" &&
					err.Error() != "database failure" {
					t.Errorf("unexpected error: %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if session.ID != expectedID {
				t.Errorf("unexpected session ID: %v", session.ID)
			}

			if len(db.lastArgs) != 6 {
				t.Errorf("expected 6 SQL arguments, got %d", len(db.lastArgs))
			}
		})
	}
}

func TestGetByID(t *testing.T) {
	expected := newTestSession()

	tests := []struct {
		name    string
		rowErr  error
		wantErr bool
	}{
		{name: "success"},
		{
			name:    "session not found",
			rowErr:  pgx.ErrNoRows,
			wantErr: true,
		},
		{
			name:    "database error",
			rowErr:  errors.New("database failure"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakeSessionDB{
				queryRow: &fakeSessionRow{
					values: []any{
						expected.ID,
						expected.CarNumber,
						expected.ZoneID,
						expected.TariffID,
						expected.StartedAt,
						nil,
						expected.Status,
					},
					err: tt.rowErr,
				},
			}

			repo := &PostgresRepository{DB: db}

			session, err := repo.GetByID(
				context.Background(),
				expected.ID.String(),
			)

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr {
				if session != nil {
					t.Error("expected nil session on error")
				}
				return
			}

			if session.ID != expected.ID {
				t.Errorf("unexpected ID: %v", session.ID)
			}

			if session.CarNumber != expected.CarNumber {
				t.Errorf("unexpected car number: %s", session.CarNumber)
			}

			if session.ZoneID != expected.ZoneID {
				t.Errorf("unexpected zone ID: %v", session.ZoneID)
			}

			if session.TariffID != expected.TariffID {
				t.Errorf("unexpected tariff ID: %v", session.TariffID)
			}

			if session.Status != expected.Status {
				t.Errorf("unexpected status: %s", session.Status)
			}

			if !session.StartedAt.Equal(expected.StartedAt) {
				t.Errorf("unexpected start time: %v", session.StartedAt)
			}
		})
	}
}

func TestGetPricePerHour(t *testing.T) {
	tests := []struct {
		name      string
		price     float64
		rowErr    error
		wantPrice float64
		wantErr   bool
	}{
		{
			name:      "success",
			price:     100,
			wantPrice: 100,
		},
		{
			name:    "active tariff not found",
			rowErr:  pgx.ErrNoRows,
			wantErr: true,
		},
		{
			name:    "database error",
			rowErr:  errors.New("database failure"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakeSessionDB{
				queryRow: &fakeSessionRow{
					values: []any{tt.price},
					err:    tt.rowErr,
				},
			}

			repo := &PostgresRepository{DB: db}

			price, err := repo.GetPricePerHour(
				context.Background(),
				uuid.New().String(),
			)

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr {
				if price != 0 {
					t.Errorf("expected price 0, got %v", price)
				}
				return
			}

			if price != tt.wantPrice {
				t.Errorf("expected price %v, got %v", tt.wantPrice, price)
			}
		})
	}
}

func TestCloseSession(t *testing.T) {
	tests := []struct {
		name      string
		rows      int64
		execError error
		wantErr   bool
	}{
		{
			name: "success",
			rows: 1,
		},
		{
			name:    "active session not found",
			rows:    0,
			wantErr: true,
		},
		{
			name:      "database error",
			rows:      0,
			execError: errors.New("database failure"),
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := &fakeSessionDB{
				rows:      tt.rows,
				execError: tt.execError,
			}

			repo := &PostgresRepository{DB: db}

			err := repo.CloseSession(
				context.Background(),
				uuid.New().String(),
			)

			if !strings.Contains(db.lastQuery, "SET status = 'CLOSED'") {
				t.Errorf("SQL query must set session status to CLOSED")
			}

			if !strings.Contains(db.lastQuery, "ended_at = NOW()") {
				t.Errorf("SQL query must set ended_at")
			}

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if tt.name == "database error" &&
				!strings.Contains(err.Error(), "failed to close parking session") {
				t.Errorf("unexpected error: %v", err)
			}

			if tt.name == "active session not found" &&
				!strings.Contains(err.Error(), "active parking session not found") {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
