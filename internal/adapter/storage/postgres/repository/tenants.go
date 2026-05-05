package repository

import (
	"context"
	"fmt"

	"github.com/partypalace/venue/domain"
	"github.com/partypalace/venue/internal/db"
)

type TenantRepository struct {
	DB *db.DB
}

func NewTenantRepository(d *db.DB) *TenantRepository {
	return &TenantRepository{DB: d}
}

func (r *TenantRepository) CreateTenant(ctx context.Context, tenant *domain.Tenant) (*domain.Tenant, error) {
	query, args, err := r.DB.QueryBuilder.
		Insert("tenants").
		Columns(
			"legal_name",
			"trade_name",
			"pan_number",
			"vat_number",
			"registration_certificate_url",
			"onboarding_status",
			"commission_rate",
			"payout_schedule",
			"contact_email",
			"contact_phone",
			"contact_person_name",
		).
		Values(
			tenant.LegalName,
			tenant.TradeName,
			tenant.PanNumber,
			tenant.VatNumber,
			tenant.RegistrationCertificateURL,
			tenant.OnboardingStatus,
			tenant.CommissionRate,
			tenant.PayoutSchedule,
			tenant.ContactEmail,
			tenant.ContactPhone,
			tenant.ContactPersonName,
		).
		Suffix(`RETURNING
			id, legal_name, trade_name`).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("TenantRepo.Create build: %w", err)
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&tenant.ID,
		&tenant.LegalName,
		&tenant.TradeName,
	)
	if err != nil {
		return nil, fmt.Errorf("TenantRepo.Create scan: %w", err)
	}

	return tenant, nil
}
