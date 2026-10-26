package router

import (
	"github.com/gin-gonic/gin"

	"mavlink-device-management-service/internal/presentation/http/handler"
	"mavlink-device-management-service/internal/presentation/http/middleware"
)

// Handlers are the HTTP endpoints registered in this phase.
type Handlers struct {
	Health *handler.Health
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
	return r
}
