package middleware

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"mavlink-device-management-service/internal/infrastructure/logging"
)

// Logging writes method, path, and status. It does not write the body or secrets.
func Logging() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		slog.Info("http",
			"method", c.Request.Method,
			"path", path,
			"status", c.Writer.Status(),
			"request_id", logging.RequestID(c.Request.Context()),
		)
	}
}
