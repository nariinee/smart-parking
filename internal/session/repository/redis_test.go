package repository

import (
	"context"
	"reflect"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newTestRedisRepository(t *testing.T) (*RedisRepository, *miniredis.Miniredis) {
	t.Helper()

	server, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}

	client := redis.NewClient(&redis.Options{
		Addr: server.Addr(),
	})

	t.Cleanup(func() {
		_ = client.Close()
		server.Close()
	})

	return NewRedisRepository(client), server
}

func TestSaveAndGetSession(t *testing.T) {
	repo, server := newTestRedisRepository(t)
	ctx := context.Background()
	session := newTestSession()

	if err := repo.SaveSession(ctx, session); err != nil {
		t.Fatalf("SaveSession returned error: %v", err)
	}

	key := "parking:session:" + session.ID.String()
	if !server.Exists(key) {
		t.Fatal("expected session to exist in Redis")
	}

	got, err := repo.GetSession(ctx, session.ID.String())
	if err != nil {
		t.Fatalf("GetSession returned error: %v", err)
	}

	if !reflect.DeepEqual(got, session) {
		t.Errorf("got session %+v, want %+v", got, session)
	}
}

func TestDeleteSession(t *testing.T) {
	repo, server := newTestRedisRepository(t)
	ctx := context.Background()
	session := newTestSession()

	if err := repo.SaveSession(ctx, session); err != nil {
		t.Fatalf("SaveSession returned error: %v", err)
	}

	if err := repo.DeleteSession(ctx, session.ID.String()); err != nil {
		t.Fatalf("DeleteSession returned error: %v", err)
	}

	key := "parking:session:" + session.ID.String()
	if server.Exists(key) {
		t.Error("expected session to be deleted from Redis")
	}
}

func TestGetSessionNotFound(t *testing.T) {
	repo, _ := newTestRedisRepository(t)

	_, err := repo.GetSession(context.Background(), "missing-session")

	if err == nil {
		t.Fatal("expected error for missing session")
	}
}

func TestGetSessionInvalidJSON(t *testing.T) {
	repo, server := newTestRedisRepository(t)

	sessionID := "invalid-session"
	key := "parking:session:" + sessionID

	if err := server.Set(key, "{invalid json"); err != nil {
		t.Fatalf("failed to set test data: %v", err)
	}

	_, err := repo.GetSession(context.Background(), sessionID)

	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestSaveSessionRedisError(t *testing.T) {
	repo, server := newTestRedisRepository(t)
	session := newTestSession()

	server.Close()

	err := repo.SaveSession(context.Background(), session)

	if err == nil {
		t.Fatal("expected Redis connection error")
	}
}

func TestGetSessionRedisError(t *testing.T) {
	repo, server := newTestRedisRepository(t)

	server.Close()

	_, err := repo.GetSession(context.Background(), "some-session")

	if err == nil {
		t.Fatal("expected Redis connection error")
	}
}

func TestDeleteSessionRedisError(t *testing.T) {
	repo, server := newTestRedisRepository(t)

	server.Close()

	err := repo.DeleteSession(context.Background(), "some-session")

	if err == nil {
		t.Fatal("expected Redis connection error")
	}
}
