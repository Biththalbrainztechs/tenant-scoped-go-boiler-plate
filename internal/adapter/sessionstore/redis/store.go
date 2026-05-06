package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/config"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/port"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Store struct {
	cfg    *config.Session
	client *redis.Client
}

// New initializes a redis-backed session store.
// Session data is stored server-side in Redis keyed by sessionID.
func New(cfg *config.Session) (port.SessionStore, error) {
	if cfg == nil || cfg.Redis == nil {
		return nil, errors.New("session redis configuration is missing")
	}
	if cfg.Redis.Addr == "" {
		return nil, errors.New("SESSION_REDIS_ADDR must be provided when using redis session driver")
	}

	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &Store{cfg: cfg, client: client}, nil
}

func (s *Store) Save(ctx context.Context, state *domain.SessionState) error {
	if state == nil {
		return errors.New("session state is required")
	}
	if state.SessionID == uuid.Nil {
		return errors.New("session ID is required")
	}
	now := time.Now()
	state.IssuedAt = now
	state.ExpiresAt = now.Add(s.cfg.TTL)

	// Store session data in Redis keyed by sessionID
	payload, err := json.Marshal(state)
	if err != nil {
		return err
	}

	key := s.key(state.SessionID.String())
	if err := s.client.Set(ctx, key, payload, s.cfg.TTL).Err(); err != nil {
		return err
	}

	return nil
}

func (s *Store) Load(ctx context.Context, sessionID string) (*domain.SessionState, error) {
	if sessionID == "" {
		return nil, errors.New("session ID is empty")
	}

	// Fetch session data from Redis using sessionID as key
	raw, err := s.client.Get(ctx, s.key(sessionID)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, errors.New("session not found")
		}
		return nil, err
	}

	var state domain.SessionState
	if err := json.Unmarshal(raw, &state); err != nil {
		return nil, err
	}
	return &state, nil
}

func (s *Store) Delete(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return nil
	}
	return s.client.Del(ctx, s.key(sessionID)).Err()
}

func (s *Store) key(id string) string {
	prefix := s.cfg.Redis.Prefix
	if prefix == "" {
		prefix = "session"
	}
	return fmt.Sprintf("%s:%s", prefix, id)
}
