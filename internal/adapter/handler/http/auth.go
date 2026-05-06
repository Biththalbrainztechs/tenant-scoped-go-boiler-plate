package http

import (
	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/handler/http/dto"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/domain"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/port"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService port.AuthService
}

func NewAuthHandler(authService port.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}
func (h *AuthHandler) RootLogin(ctx *gin.Context) {
	var req dto.RootLoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}
	loginDetails := &domain.Login{
		Email:    req.Email,
		Password: req.Password,
	}
	result, err := h.authService.RootLogin(ctx, loginDetails)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, dto.ToLoginResponse(result))

}

func (h *AuthHandler) PlatformLogin(ctx *gin.Context) {
	var req dto.PlatformLoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}
	loginDetails := &domain.Login{
		Email:    req.Email,
		Password: req.Password,
	}
	result, err := h.authService.PlatformLogin(ctx, loginDetails)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, dto.ToLoginResponse(result))

}
