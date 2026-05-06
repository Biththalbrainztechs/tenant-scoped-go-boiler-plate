package http

import (
	"fmt"

	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/handler/http/dto"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/port"
	"github.com/gin-gonic/gin"
)

type TenantHandler struct {
	svc port.TenantsService
}

func NewTenantHandler(svc port.TenantsService) *TenantHandler {
	return &TenantHandler{svc: svc}
}
func (h *TenantHandler) CreateTenant(ctx *gin.Context) {

	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		fmt.Println("hereee")
		validationError(ctx, domain.ErrEmptyAuthorizationHeader)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		fmt.Println("hereee 1")

		validationError(ctx, domain.ErrInvalidAuthorizationHeader)
		return
	}

	var req dto.CreateTenantRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	req.CreatedBy = userPayload.UserId

	tenant, err := h.svc.CreateTenant(ctx, req)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, dto.ToCreateTenant(tenant))
}
