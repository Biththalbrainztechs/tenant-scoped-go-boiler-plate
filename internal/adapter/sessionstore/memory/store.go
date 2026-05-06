package memory

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/config"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/port"
	"github.com/google/uuid"
)

type Store struct {
	mu       sync.RWMutex
	sessions map[string]*sessionEntry
	cfg      *config.Session
}

type sessionEntry struct {
	data      *domain.SessionState
	expiresAt time.Time
}

// New returns an in-memory session store implementation.
// Sessions are keyed by sessionID from JWT payload.
func New(cfg *config.Session) (port.SessionStore, error) {
	if cfg == nil {
		return nil, errors.New("session configuration is missing")
	}

	return &Store{
		sessions: make(map[string]*sessionEntry),
		cfg:      cfg,
	}, nil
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

	// Store session in memory keyed by sessionID
	s.mu.Lock()
	defer s.mu.Unlock()

	sessionID := state.SessionID.String()
	s.sessions[sessionID] = &sessionEntry{
		data:      state,
		expiresAt: state.ExpiresAt,
	}

	return nil
}

func (s *Store) Load(ctx context.Context, sessionID string) (*domain.SessionState, error) {
	if sessionID == "" {
		return nil, errors.New("session ID is empty")
	}

	s.mu.RLock()
	entry, exists := s.sessions[sessionID]
	if !exists {
		s.mu.RUnlock()
		return nil, errors.New("session not found")
	}

	expired := time.Now().After(entry.expiresAt)
	if expired {
		s.mu.RUnlock()
		s.mu.Lock()
		if latest, ok := s.sessions[sessionID]; ok && time.Now().After(latest.expiresAt) {
			delete(s.sessions, sessionID)
		}
		s.mu.Unlock()
		return nil, errors.New("session expired")
	}

	stateCopy := *entry.data
	s.mu.RUnlock()
	return &stateCopy, nil
}

func (s *Store) Delete(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.sessions, sessionID)
	return nil
}

// Cleanup removes expired sessions (call periodically in background)
func (s *Store) Cleanup(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for id, entry := range s.sessions {
		if now.After(entry.expiresAt) {
			delete(s.sessions, id)
		}
	}
	return nil
}

// Stats returns in-memory session statistics (useful for monitoring)
func (s *Store) Stats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	activeSessions := 0
	expiredSessions := 0
	now := time.Now()

	for _, entry := range s.sessions {
		if now.Before(entry.expiresAt) {
			activeSessions++
		} else {
			expiredSessions++
		}
	}

	return map[string]interface{}{
		"active_sessions":  activeSessions,
		"expired_sessions": expiredSessions,
		"total_sessions":   len(s.sessions),
	}
}
