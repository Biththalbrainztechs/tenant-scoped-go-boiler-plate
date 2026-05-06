package port

import (
	"context"

	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/handler/http/dto"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
)

type UserRepository interface {
	CreateUser(ctx context.Context, in *domain.User) (*domain.User, error)
	GetTenantAdmin(ctx context.Context, login domain.Login) (*domain.BasicDetails, error)
	GetPlatformUser(ctx context.Context, login domain.Login) (*domain.BasicDetails, error)
}

type UserService interface {
	CreateTenantAdminUser(ctx context.Context, req dto.CreateTenantAdminUserRequest) (*domain.User, error)
	CreateSuperAdmin(ctx context.Context, req dto.CreateSuperAdminRequest) (*domain.User, error)
}
