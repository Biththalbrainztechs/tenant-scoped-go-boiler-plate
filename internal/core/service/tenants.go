package service

import (
	"context"

	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/handler/http/dto"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/port"
)

type TenantService struct {
	repo port.TenantsRepository
}

func NewTenantService(repo port.TenantsRepository) *TenantService {
	return &TenantService{repo: repo}
}
func (s *TenantService) CreateTenant(ctx context.Context, req dto.CreateTenantRequest) (*domain.Tenant, error) {
	tenant, err := domain.NewTenant(
		req.LegalName,
		req.TradeName,
		req.PanNumber,
		req.VatNumber,
		req.RegistrationCertificateURL,
		req.ContactEmail,
		req.ContactPhone,
		req.ContactPersonName,
		req.CreatedBy,
	)
	if err != nil {
		return nil, err
	}

	created, err := s.repo.CreateTenant(ctx, tenant)
	if err != nil {
		return nil, err
	}

	return created, nil
}
