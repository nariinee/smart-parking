package config

import (
	"testing"
)

func TestDatabaseURLFromEnv(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want string
	}{
		{
			name: "default URL",
			env:  "",
			want: defaultDatabaseURL,
		},
		{
			name: "custom URL",
			env:  "postgres://test:test@localhost:5433/testdb",
			want: "postgres://test:test@localhost:5433/testdb",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", tt.env)

			got := databaseURLFromEnv()
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConnectDBInvalidURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "://invalid-url")

	pool, err := ConnectDB()

	if err == nil {
		if pool != nil {
			pool.Close()
		}
		t.Fatal("expected error for invalid database URL")
	}

	if pool != nil {
		pool.Close()
		t.Error("expected nil pool")
	}
}

func TestConnectDBUnreachable(t *testing.T) {
	t.Setenv(
		"DATABASE_URL",
		"postgres://parking_user:parking_pass@127.0.0.1:1/smart_parking?sslmode=disable",
	)

	pool, err := ConnectDB()

	if err == nil {
		if pool != nil {
			pool.Close()
		}
		t.Fatal("expected connection error")
	}

	if pool != nil {
		pool.Close()
		t.Error("expected nil pool")
	}
}
