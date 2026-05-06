package dto

import (
	"time"

	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
	"github.com/google/uuid"
)

type CreateTenantRequest struct {
	LegalName                  string  `json:"legal_name"                    binding:"required"`
	TradeName                  *string `json:"trade_name"`
	PanNumber                  *string `json:"pan_number"`
	VatNumber                  *string `json:"vat_number"`
	RegistrationCertificateURL *string `json:"registration_certificate_url"`
	ContactEmail               string  `json:"contact_email"                 binding:"required,email"`
	ContactPhone               string  `json:"contact_phone"                 binding:"required"`
	ContactPersonName          *string `json:"contact_person_name"`
	CreatedBy                  uuid.UUID
}
type TenantResponse struct {
	ID                         uuid.UUID               `json:"id"`
	LegalName                  string                  `json:"legal_name"`
	TradeName                  *string                 `json:"trade_name"`
	PanNumber                  *string                 `json:"pan_number"`
	VatNumber                  *string                 `json:"vat_number"`
	RegistrationCertificateURL *string                 `json:"registration_certificate_url"`
	OnboardingStatus           domain.OnboardingStatus `json:"onboarding_status"`
	KycVerifiedAt              *time.Time              `json:"kyc_verified_at"`
	KycVerifiedBy              *uuid.UUID              `json:"kyc_verified_by"`
	CommissionRate             domain.ComissionRate    `json:"commission_rate"`
	PayoutSchedule             domain.PaymentSchedule  `json:"payout_schedule"`
	ContactEmail               string                  `json:"contact_email"`
	ContactPhone               string                  `json:"contact_phone"`
	ContactPersonName          *string                 `json:"contact_person_name"`
	CreatedAt                  time.Time               `json:"created_at"`
	UpdatedAt                  time.Time               `json:"updated_at"`
}
type CreateTenantResponse struct {
	ID        uuid.UUID `json:"id"`
	LegalName string    `json:"legal_name"`
	TradeName *string   `json:"trade_name"`
}

func ToCreateTenant(t *domain.Tenant) CreateTenantResponse {
	return CreateTenantResponse{
		ID:        t.ID,
		LegalName: t.LegalName,
		TradeName: t.TradeName,
	}
}
