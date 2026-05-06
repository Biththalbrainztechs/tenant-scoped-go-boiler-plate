package http

import (
	"github.com/BrainzTechs/venue_management_go_backend/internal/adapter/config"
	"github.com/BrainzTechs/venue_management_go_backend/internal/core/port"
	"github.com/gin-gonic/gin"
)

type Router struct {
	*gin.Engine
}

func NewRouter(
	config *config.Container,
	sessionStore port.SessionStore,
	token port.TokenService,
	userHandler UserHandler,
	TenantHandler TenantHandler,
	authHandler AuthHandler,
) (*Router, error) {

	if config.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	//CORS
	if !config.HTTP.UseFunctionURLCORS {
		// allowedOrigins := config.HTTP.AllowedOrigins
		router.Use(CORSMiddleware())
	}

	api := router.Group("/api")

	create := api.Group("/register")
	{
		create.POST("/superadmin", userHandler.CreateSuperAdmin)
	}

	auth := api.Group("/auth")
	{
		auth.POST("/root-login", authHandler.RootLogin)
		auth.POST("/platform-login", authHandler.PlatformLogin)
	}

	superAdmin := api.Group("/admin").Use(authMiddleware(token, sessionStore))
	{
		superAdmin.POST("/onboard/tenant-admin", userHandler.CreateAdminUser)
		superAdmin.POST("/onboard/tenant", TenantHandler.CreateTenant)
		// superAdmin.POST("/onboard-tenant", tenantHandler.CreateTenant)

	}

	return &Router{
		router,
	}, nil
}
func (r *Router) Serve(listenAddr string) error {
	return r.Run(listenAddr)
}
