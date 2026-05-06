package port

import (
	"context"
	"time"

	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
	"github.com/google/uuid"
)

type TokenService interface {
	CreateAccessToken(user *domain.BasicDetails, sessionID uuid.UUID) (string, error)
	VerifyAccessToken(token string) (*domain.TokenPayload, error)
	CreateRefreshToken(userID, sessionID uuid.UUID) (string, error)
	VerifyRefreshToken(token string) (*domain.RefreshTokenPayload, error)
	GetRefreshDuration() time.Duration
}

type AuthService interface {
	RootLogin(ctx context.Context, details *domain.Login) (*domain.LoginResponse, error)
	PlatformLogin(ctx context.Context, details *domain.Login) (*domain.LoginResponse, error)
}
