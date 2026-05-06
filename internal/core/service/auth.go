package service

import (
	"context"

	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
	valueobjects "github.com/BrainzTechs/venue_management_go_backend/internal/core/domain/valuobjects"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/port"
	"github.com/google/uuid"
)

type AuthService struct {
	repo port.UserRepository
	ts   port.TokenService
}

func NewAuthService(userRepo port.UserRepository, tokenService port.TokenService) *AuthService {
	return &AuthService{
		repo: userRepo,
		ts:   tokenService,
	}
}
func (as *AuthService) RootLogin(ctx context.Context, details *domain.Login) (*domain.LoginResponse, error) {
	sessionID := uuid.New()
	user, err := as.repo.GetTenantAdmin(ctx, *details)
	if err != nil {
		return nil, err
	}

	passwordVO, err := valueobjects.NewPasswordFromHash(user.Password.Hash())
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	if err := passwordVO.Verify(details.Password); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	accessToken, err := as.ts.CreateAccessToken(user, sessionID)
	if err != nil {
		return nil, err
	}
	return &domain.LoginResponse{
		AccessToken: accessToken,
		SessionID:   sessionID,
		UserID:      user.ID,
		UserType:    string(user.UserType),
		TenantID:    user.TenantID,
	}, nil

}
func (as *AuthService) PlatformLogin(ctx context.Context, details *domain.Login) (*domain.LoginResponse, error) {
	sessionID := uuid.New()
	user, err := as.repo.GetPlatformUser(ctx, *details)
	if err != nil {

		return nil, err
	}
	passwordVO, err := valueobjects.NewPasswordFromHash(user.Password.Hash())
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	if err := passwordVO.Verify(details.Password); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	accessToken, err := as.ts.CreateAccessToken(user, sessionID)
	if err != nil {
		return nil, err
	}
	return &domain.LoginResponse{
		AccessToken: accessToken,
		SessionID:   sessionID,
		UserID:      user.ID,
		UserType:    string(user.UserType),
	}, nil

}
