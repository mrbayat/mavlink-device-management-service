package middleware

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"mavlink-device-management-service/internal/infrastructure/logging"
)

// Recovery turns a panic into status 500.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("panic recovered",
					"request_id", logging.RequestID(c.Request.Context()),
					"path", c.Request.URL.Path,
				)
				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}()
		c.Next()
	}
}
