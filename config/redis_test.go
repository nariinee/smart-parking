package config

import (
	"testing"

	"github.com/alicebob/miniredis/v2"
)

func TestRedisAddressFromEnv(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want string
	}{
		{
			name: "default address",
			env:  "",
			want: "localhost:6379",
		},
		{
			name: "custom address",
			env:  "localhost:6380",
			want: "localhost:6380",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("REDIS_ADDRESS", tt.env)

			got := redisAddressFromEnv()
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConnectRedisSuccess(t *testing.T) {
	server, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	defer server.Close()

	t.Setenv("REDIS_ADDRESS", server.Addr())

	client, err := ConnectRedis()
	if err != nil {
		t.Fatalf("ConnectRedis returned error: %v", err)
	}
	defer client.Close()

	if err := client.Ping(t.Context()).Err(); err != nil {
		t.Errorf("Redis ping failed: %v", err)
	}
}

func TestConnectRedisFailure(t *testing.T) {
	t.Setenv("REDIS_ADDRESS", "127.0.0.1:1")

	client, err := ConnectRedis()

	if err == nil {
		if client != nil {
			client.Close()
		}
		t.Fatal("expected Redis connection error")
	}

	if client != nil {
		client.Close()
		t.Error("expected nil client")
	}
}
