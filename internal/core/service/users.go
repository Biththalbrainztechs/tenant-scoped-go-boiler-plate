package service

import (
	"context"
	"fmt"

	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/handler/http/dto"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
	valueobjects "github.com/BrainzTechs/venue_management_go_backend/internal/core/domain/valuobjects"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/port"
)

type UserService struct {
	repo port.UserRepository
}

func NewUserService(repo port.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateTenantAdminUser(ctx context.Context, req dto.CreateTenantAdminUserRequest) (*domain.User, error) {

	tempPassword, err := domain.GenerateTempPassword()
	if err != nil {
		return nil, fmt.Errorf("CreateAdminUser: generate temp password: %w", err)
	}

	pwd, err := valueobjects.NewPassword(tempPassword)
	if err != nil {
		return nil, err
	}

	user, err := domain.NewTenantAdminUser(domain.UserTypeTenantAdmin, req.Email, req.FullName, *pwd, req.TenantID)
	if err != nil {
		return nil, err
	}

	created, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	fmt.Println("this is the temporary password for the venue admin", tempPassword)

	return created, nil
}
func (s *UserService) CreateSuperAdmin(ctx context.Context, req dto.CreateSuperAdminRequest) (*domain.User, error) {

	pwd, err := valueobjects.NewPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user, err := domain.NewSuperAdmin(domain.UserTypePlatformAdmin, req.Email, req.FullName, *pwd)
	if err != nil {
		return nil, err
	}

	created, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	return created, nil
}
