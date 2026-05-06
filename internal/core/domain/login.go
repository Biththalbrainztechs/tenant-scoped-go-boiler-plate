package domain

import "github.com/google/uuid"

type Login struct {
	UserName   string    `json:"user_name"`
	TenantSlug string    `json:"tenant_slug"`
	Email      string    `json:"email"`
	Password   string    `json:"password"`
	TenantID   uuid.UUID `json:"tenant_id"`
}
type LoginResponse struct {
	AccessToken string     `json:"access_token"`
	SessionID   uuid.UUID  `json:"session_id"`
	UserID      uuid.UUID  `json:"user_id"`
	TenantID    *uuid.UUID `json:"tenant_id,omitempty"`
	UserType    string     `json:"user_type"`
}
