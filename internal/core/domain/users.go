package domain

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	valueobjects "github.com/BrainzTechs/venue_management_go_backend/internal/core/domain/valuobjects"
	"github.com/google/uuid"
)

const tempPasswordChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%"

// GenerateTempPassword produces a cryptographically random 12-character password.
// It is sent to the admin via email on account creation and must be changed on first login.
func GenerateTempPassword() (string, error) {
	b := make([]byte, 12)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(tempPasswordChars))))
		if err != nil {
			return "", fmt.Errorf("generate temp password: %w", err)
		}
		b[i] = tempPasswordChars[n.Int64()]
	}
	return string(b), nil
}

type UserType string

const (
	UserTypeCustomer      UserType = "customer"
	UserTypeTenantAdmin   UserType = "tenant_admin"
	UserTypePlatformAdmin UserType = "platform_admin"
)

type User struct {
	ID                uuid.UUID
	Phone             *string
	Email             *string
	FullName          *string
	UserType          UserType
	UserName          string
	Password          valueobjects.Password
	TenantID          uuid.UUID
	IsPasswordExpired bool
	CreatedAt         time.Time
	UpdatedAt         *time.Time
	LastLoginAt       *time.Time
}

func NewTenantAdminUser(userType UserType, email, fullName string, pwd valueobjects.Password, tenantID uuid.UUID) (*User, error) {
	if email == "" {
		return nil, fmt.Errorf("email is required for admin users")
	}
	if userType != UserTypeTenantAdmin && userType != UserTypePlatformAdmin {
		return nil, fmt.Errorf("invalid admin user type: %s", userType)
	}

	var name *string
	if fullName != "" {
		name = &fullName
	}

	return &User{
		TenantID:          tenantID,
		Email:             &email,
		FullName:          name,
		UserType:          userType,
		Password:          pwd,
		IsPasswordExpired: true,
	}, nil
}
func NewSuperAdmin(userType UserType, email, fullName string, pwd valueobjects.Password) (*User, error) {
	if email == "" {
		return nil, fmt.Errorf("email is required for admin users")
	}
	if userType != UserTypeTenantAdmin && userType != UserTypePlatformAdmin {
		return nil, fmt.Errorf("invalid admin user type: %s", userType)
	}

	var name *string
	if fullName != "" {
		name = &fullName
	}

	return &User{
		Email:             &email,
		FullName:          name,
		UserType:          userType,
		Password:          pwd,
		IsPasswordExpired: false,
	}, nil
}

type BasicDetails struct {
	ID       uuid.UUID             `db:"id"`
	UserType UserType              `db:"user_type"`
	TenantID *uuid.UUID            `db:"tenant_id"`
	Email    *string               `db:"email"`
	Username *string               `db:"username"`
	Password valueobjects.Password `db:"password_hash"`
	FullName string                `db:"full_name"`
}
