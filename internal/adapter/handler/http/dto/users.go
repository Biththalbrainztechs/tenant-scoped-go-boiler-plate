package dto

import (
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
	"github.com/google/uuid"
)

type CreateSuperAdminRequest struct {
	Email    string `json:"email"     binding:"required,email"`
	FullName string `json:"full_name" binding:"required"`
	Password string `json:"password" binding:"required"`
}
type CreateAdminUserRequest struct {
	Email    string          `json:"email"     binding:"required,email"`
	FullName string          `json:"full_name" binding:"required"`
	UserType domain.UserType `json:"user_type" binding:"required,oneof=tenant_admin platform_admin"`
}
type ChangePasswordRequest struct {
	NewPassword     string `json:"new_password"     binding:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" binding:"required,min=8"`
}
type CreaterUserResponse struct {
	ID       uuid.UUID       `json:"id"`
	Phone    *string         `json:"phone"`
	Email    *string         `json:"email"`
	FullName *string         `json:"full_name"`
	UserType domain.UserType `json:"user_type"`
}

func NewCreateUserResponse(u *domain.User) CreaterUserResponse {
	return CreaterUserResponse{
		ID:       u.ID,
		Phone:    u.Phone,
		Email:    u.Email,
		FullName: u.FullName,
		UserType: u.UserType,
	}
}
