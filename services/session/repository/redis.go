package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"smart-parking/shared/models"

	"github.com/redis/go-redis/v9"
)

type RedisRepository struct {
	Client *redis.Client
}

func NewRedisRepository(client *redis.Client) *RedisRepository {
	return &RedisRepository{
		Client: client,
	}
}

// Сохраняет активную парковочную сессию в Redis.
func (r *RedisRepository) SaveSession(ctx context.Context, session *models.Session) error {
	data, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("failed to encode session: %w", err)
	}

	key := "parking:session:" + session.ID.String()

	if err := r.Client.Set(ctx, key, data, 24*time.Hour).Err(); err != nil {
		return fmt.Errorf("failed to save session to Redis: %w", err)
	}

	return nil
}

// Удаляет парковочную сессию из Redis.
func (r *RedisRepository) DeleteSession(ctx context.Context, sessionID string) error {
	key := "parking:session:" + sessionID

	if err := r.Client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete session from Redis: %w", err)
	}

	return nil
}

// Получает парковочную сессию из Redis.
func (r *RedisRepository) GetSession(ctx context.Context, sessionID string) (*models.Session, error) {
	key := "parking:session:" + sessionID

	data, err := r.Client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, fmt.Errorf("failed to get session from Redis: %w", err)
	}

	var session models.Session

	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("failed to decode session: %w", err)
	}

	return &session, nil
}
