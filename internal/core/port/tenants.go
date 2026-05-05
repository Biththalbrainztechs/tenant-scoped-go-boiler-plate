package port

import (
	"context"

	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/handler/http/dto"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
)

type TenantsRepository interface {
	CreateTenant(ctx context.Context, tenant *domain.Tenant) (*domain.Tenant, error)
}

type TenantsService interface {
	CreateTenant(ctx context.Context, req dto.CreateTenantRequest) (*domain.Tenant, error)
}
