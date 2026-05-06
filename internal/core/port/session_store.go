package port

import (
	"context"

	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
)

type SessionStore interface {
	Save(ctx context.Context, state *domain.SessionState) error
	Load(ctx context.Context, sessionID string) (*domain.SessionState, error)
	Delete(ctx context.Context, sessionID string) error
}
