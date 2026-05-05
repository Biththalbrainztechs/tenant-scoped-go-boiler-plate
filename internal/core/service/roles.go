package service

import (
	"context"

	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/port"
)

type RoleService struct {
	Repo port.RoleRepository
}

func NewRoleService(repo port.RoleRepository) *RoleService {
	return &RoleService{
		Repo: repo,
	}
}
func (s *RoleService) CreateRole(ctx context.Context, role *domain.Role) (*domain.Role, error) {

	_, err := s.Repo.CreateRole(ctx, role)
	if err != nil {

		return nil, err
	}

	return role, err
}
