package port

import (
	"context"

	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
)

type RoleRepository interface {
	CreateRole(ctx context.Context, role *domain.Role) (*domain.Role, error)
}

type RoleService interface {
	CreateRole(ctx context.Context, role *domain.Role) (*domain.Role, error)
}
