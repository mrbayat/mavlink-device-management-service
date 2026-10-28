package router

import (
	"github.com/gin-gonic/gin"

	"mavlink-device-management-service/internal/presentation/http/handler"
	"mavlink-device-management-service/internal/presentation/http/middleware"
)

// Handlers are the HTTP endpoints registered in this phase.
type Handlers struct {
	Health     *handler.Health
	Identities *handler.Identities
	Grants     *handler.Grants
	Certs      *handler.Certs
	Policy     *handler.Policy
	Auth       *handler.Auth
}

// New builds a Gin engine with Correlation, Recovery, and Logging.
func New(h Handlers, runMode string) *gin.Engine {
	if runMode == "" {
		runMode = gin.ReleaseMode
	}
	gin.SetMode(runMode)
	r := gin.New()
	r.Use(
		middleware.Correlation(),
		middleware.Recovery(),
		middleware.Logging(),
	)
	r.GET("/health", h.Health.Handle)
	if h.Auth != nil {
		g := r.Group("/api/management/v1/auth")
		g.POST("/login", h.Auth.Login)
		g.POST("/refresh", h.Auth.Refresh)
		g.POST("/logout", h.Auth.Logout)
	}
	if h.Identities != nil {
		g := r.Group("/api/management/v1/identities")
		g.POST("", h.Identities.Create)
		g.GET("", h.Identities.List)
		g.GET("/:id", h.Identities.Get)
		g.POST("/:id/deactivate", h.Identities.Deactivate)
		g.POST("/:id/activate", h.Identities.Activate)
	}
	if h.Grants != nil {
		g := r.Group("/api/management/v1/grants")
		g.POST("", h.Grants.Create)
		g.GET("", h.Grants.List)
		g.GET("/:id", h.Grants.Get)
		g.POST("/:id/deactivate", h.Grants.Deactivate)
		g.POST("/:id/activate", h.Grants.Activate)
	}
	if h.Certs != nil {
		g := r.Group("/api/management/v1/certs")
		g.POST("/ca", h.Certs.IssueCA)
		g.POST("/client", h.Certs.IssueClient)
		g.POST("/server", h.Certs.IssueServer)
	}
	if h.Policy != nil {
		r.POST("/api/management/v1/router/publish", h.Policy.Publish)
		g := r.Group("/api/management/v1/router/publications")
		g.GET("", h.Policy.List)
		g.GET("/:id", h.Policy.Get)
	}
	return r
}
