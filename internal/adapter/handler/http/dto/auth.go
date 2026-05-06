package dto

import (
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
	"github.com/google/uuid"
)

type RootLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password" binding:"required"`
}
type PlatformLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password" binding:"required"`
}
type LoginResponse struct {
	AccessToken string     `json:"access_token"`
	SessionID   uuid.UUID  `json:"session_id"`
	UserID      uuid.UUID  `json:"user_id"`
	TenantID    *uuid.UUID `json:"tenant_id,omitempty"`
	UserType    string     `json:"user_type"`
}

func ToLoginResponse(result *domain.LoginResponse) LoginResponse {
	return LoginResponse{
		AccessToken: result.AccessToken,
		SessionID:   result.SessionID,
		UserID:      result.UserID,
		TenantID:    result.TenantID,
		UserType:    result.UserType,
	}
}
