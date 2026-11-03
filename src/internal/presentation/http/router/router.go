package router

import (
	"github.com/gin-gonic/gin"

	"mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/domain/user"
	"mavlink-device-management-service/internal/presentation/http/handler"
	"mavlink-device-management-service/internal/presentation/http/middleware"
)

// Handlers are the HTTP endpoints registered in this phase.
type Handlers struct {
	Health           *handler.Health
	Identities       *handler.Identities
	Grants           *handler.Grants
	Certs            *handler.Certs
	Policy           *handler.Policy
	Auth             *handler.Auth
	Users            *handler.Users
	SoftwarePackages *handler.SoftwarePackages
	SystemSettings   *handler.SystemSettings
	DroneTypes       *handler.DroneTypes
	Drones           *handler.Drones
	DMLinks          *handler.DMLinks
	GCSControllers   *handler.GCSControllers
	Connections      *handler.Connections
}

// Access is the access-cookie authenticator for protected management routes.
type Access struct {
	Codec      auth.TokenCodec
	CookieName string
}

// New builds a Gin engine with Correlation, Recovery, and Logging.
func New(h Handlers, runMode string, access Access) *gin.Engine {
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

	operator := []gin.HandlerFunc{
		middleware.RequireAccess(access.Codec, access.CookieName),
		middleware.RequireRoles(user.RoleAdmin, user.RoleSuperadmin),
	}

	if h.Auth != nil {
		public := r.Group("/api/management/v1/auth")
		public.POST("/login", h.Auth.Login)
		public.POST("/refresh", h.Auth.Refresh)
		protected := r.Group("/api/management/v1/auth", operator...)
		protected.POST("/logout", h.Auth.Logout)
		protected.POST("/change-password", h.Auth.ChangePassword)
	}
	if h.Users != nil {
		g := r.Group("/api/management/v1/users", operator...)
		g.POST("", h.Users.Create)
		g.GET("", h.Users.List)
		g.POST("/:userId/password", h.Users.SetPassword)
		g.POST("/:userId/deactivate", h.Users.Deactivate)
		g.POST("/:userId/activate", h.Users.Activate)
	}
	if h.Identities != nil {
		g := r.Group("/api/management/v1/identities", operator...)
		g.POST("", h.Identities.Create)
		g.GET("", h.Identities.List)
		g.GET("/:id", h.Identities.Get)
		g.POST("/:id/deactivate", h.Identities.Deactivate)
		g.POST("/:id/activate", h.Identities.Activate)
		g.POST("/:id/fingerprint", h.Identities.SetFingerprint)
		g.DELETE("/:id", h.Identities.Delete)
	}
	if h.Grants != nil {
		g := r.Group("/api/management/v1/grants", operator...)
		g.POST("", h.Grants.Create)
		g.GET("", h.Grants.List)
		g.GET("/:id", h.Grants.Get)
		g.POST("/:id/deactivate", h.Grants.Deactivate)
		g.POST("/:id/activate", h.Grants.Activate)
	}
	if h.Certs != nil {
		g := r.Group("/api/management/v1/certs", operator...)
		g.POST("/ca", h.Certs.IssueCA)
		g.POST("/client", h.Certs.IssueClient)
		g.POST("/server", h.Certs.IssueServer)
	}
	if h.Policy != nil {
		g := r.Group("/api/management/v1/router", operator...)
		g.POST("/publish", h.Policy.Publish)
		pubs := g.Group("/publications")
		pubs.GET("", h.Policy.List)
		pubs.GET("/:id", h.Policy.Get)
	}
	if h.SoftwarePackages != nil {
		g := r.Group("/api/management/v1/software-packages", operator...)
		g.POST("", h.SoftwarePackages.Create)
		g.GET("", h.SoftwarePackages.List)
		g.GET("/:id", h.SoftwarePackages.Get)
		g.GET("/:id/download", h.SoftwarePackages.Download)
		g.POST("/:id/deactivate", h.SoftwarePackages.Deactivate)
		g.POST("/:id/activate", h.SoftwarePackages.Activate)
		g.DELETE("/:id", h.SoftwarePackages.Delete)
	}
	if h.SystemSettings != nil {
		g := r.Group("/api/management/v1/system-settings", operator...)
		g.GET("", h.SystemSettings.Get)
		g.GET("/material", h.SystemSettings.GetMaterial)
	}
	if h.DroneTypes != nil {
		g := r.Group("/api/management/v1/drone-types", operator...)
		g.GET("", h.DroneTypes.List)
	}
	if h.Drones != nil {
		g := r.Group("/api/management/v1/drones", operator...)
		g.GET("", h.Drones.List)
		g.POST("", h.Drones.Create)
		g.GET("/:id", h.Drones.Get)
		g.PUT("/:id", h.Drones.Update)
		g.POST("/:id/deactivate", h.Drones.Deactivate)
		g.POST("/:id/activate", h.Drones.Activate)
		g.DELETE("/:id", h.Drones.Delete)
	}
	if h.DMLinks != nil {
		g := r.Group("/api/management/v1/dm-links", operator...)
		g.GET("", h.DMLinks.List)
		g.POST("", h.DMLinks.Create)
		g.GET("/:id/material", h.DMLinks.GetMaterial)
		g.GET("/:id", h.DMLinks.Get)
		g.PUT("/:id", h.DMLinks.Update)
		g.POST("/:id/deactivate", h.DMLinks.Deactivate)
		g.POST("/:id/activate", h.DMLinks.Activate)
		g.DELETE("/:id", h.DMLinks.Delete)
	}
	if h.GCSControllers != nil {
		g := r.Group("/api/management/v1/gcs-controllers", operator...)
		g.GET("", h.GCSControllers.List)
		g.POST("", h.GCSControllers.Create)
		g.GET("/:id/material", h.GCSControllers.GetMaterial)
		g.GET("/:id", h.GCSControllers.Get)
		g.PUT("/:id", h.GCSControllers.Update)
		g.POST("/:id/deactivate", h.GCSControllers.Deactivate)
		g.POST("/:id/activate", h.GCSControllers.Activate)
		g.DELETE("/:id", h.GCSControllers.Delete)
	}
	if h.Connections != nil {
		r.GET("/api/management/v1/connection-packages/:token", h.Connections.DownloadPackage)
		g := r.Group("/api/management/v1/connections", operator...)
		g.GET("", h.Connections.List)
		g.POST("", h.Connections.Create)
		g.POST("/:id/packages", h.Connections.CreatePackage)
		g.GET("/:id", h.Connections.Get)
		g.POST("/:id/deactivate", h.Connections.Deactivate)
		g.POST("/:id/activate", h.Connections.Activate)
	}
	return r
}
