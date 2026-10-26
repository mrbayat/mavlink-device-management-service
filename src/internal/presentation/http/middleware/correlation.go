package middleware

import (
	"github.com/gin-gonic/gin"

	"mavlink-device-management-service/internal/infrastructure/logging"
)

const requestIDHeader = "X-Request-Id"

// Correlation reads or creates X-Request-Id and stores it on the context.
func Correlation() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(requestIDHeader)
		if id == "" {
			id = logging.NewRequestID()
		}
		c.Request = c.Request.WithContext(logging.WithRequestID(c.Request.Context(), id))
		c.Header(requestIDHeader, id)
		c.Next()
	}
}
