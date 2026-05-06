package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type ComissionRate string
type OnboardingStatus string
type PaymentSchedule string

const (
	DefaultComissionRate ComissionRate = "8"
)

const (
	PendingOnboardingStatus OnboardingStatus = "pending"
)
const (
	WeeklypaymentSchedule PaymentSchedule = "weekly"
)

type Tenant struct {
	ID                         uuid.UUID
	LegalName                  string
	TradeName                  *string
	PanNumber                  *string
	VatNumber                  *string
	RegistrationCertificateURL *string
	OnboardingStatus           OnboardingStatus
	KycVerifiedAt              *time.Time
	KycVerifiedBy              *uuid.UUID
	CommissionRate             ComissionRate
	PayoutSchedule             PaymentSchedule
	ContactEmail               string
	ContactPhone               string
	ContactPersonName          *string
	CreatedAt                  time.Time
	UpdatedAt                  time.Time
	CreatedBy                  uuid.UUID
}

func NewTenant(
	legalName string,
	tradeName *string,
	panNumber *string,
	vatNumber *string,
	registrationCertificateURL *string,
	contactEmail string,
	contactPhone string,
	contactPersonName *string,
) (*Tenant, error) {
	if legalName == "" {
		return nil, fmt.Errorf("legal name is required")
	}
	if contactEmail == "" {
		return nil, fmt.Errorf("contact email is required")
	}
	if contactPhone == "" {
		return nil, fmt.Errorf("contact phone is required")
	}

	return &Tenant{
		LegalName:                  legalName,
		TradeName:                  tradeName,
		PanNumber:                  panNumber,
		VatNumber:                  vatNumber,
		RegistrationCertificateURL: registrationCertificateURL,
		OnboardingStatus:           PendingOnboardingStatus,
		CommissionRate:             DefaultComissionRate,
		PayoutSchedule:             WeeklypaymentSchedule,
		ContactEmail:               contactEmail,
		ContactPhone:               contactPhone,
		ContactPersonName:          contactPersonName,
		CreatedBy:                  uuid.MustParse("6acdfb46-1ef6-4c4f-a29c-1ac4b5891230"),
	}, nil
}
