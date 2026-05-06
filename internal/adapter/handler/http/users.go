package http

import (
	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/handler/http/dto"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/port"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc port.UserService
}

func NewUserHandler(svc port.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}
func (h *UserHandler) CreateAdminUser(ctx *gin.Context) {
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrEmptyAuthorizationHeader)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrInvalidAuthorizationHeader)
		return
	}

	if userPayload.RoleName != string(domain.UserTypePlatformAdmin) {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	var req dto.CreateTenantAdminUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}
	user, err := h.svc.CreateTenantAdminUser(ctx, req)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, dto.NewCreateUserResponse(user))
}
func (h *UserHandler) CreateSuperAdmin(ctx *gin.Context) {

	var req dto.CreateSuperAdminRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	user, err := h.svc.CreateSuperAdmin(ctx, req)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, dto.NewCreateUserResponse(user))
}
