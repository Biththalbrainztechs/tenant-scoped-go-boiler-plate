package service

import "github.com/BrainzTechs/venue_management_go_backend/internal/core/port"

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
