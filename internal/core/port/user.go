package port

import (
	"context"

	"github.com/Biththalbrainztechs/go_boiler_plate/internal/core/domain"
)

type RoleRepository interface {
	CreateRole(ctx context.Context, role *domain.Role) (*domain.Role, error)
}

type RoleService interface {
	CreateRole(ctx context.Context, role *domain.Role) (*domain.Role, error)
}
