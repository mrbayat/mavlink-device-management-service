package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// Ping checks one dependency.
type Ping func(context.Context) error

// Health serves GET /health.
type Health struct {
	ping Ping
	resp response.Responder
}

// NewHealth wires the ping function supplied by composition.
func NewHealth(ping Ping, resp response.Responder) *Health {
	return &Health{ping: ping, resp: resp}
}

// Handle pings PostgreSQL and returns 200 or 503 with an empty body.
func (h *Health) Handle(c *gin.Context) {
	if h.ping != nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := h.ping(ctx); err != nil {
			slog.Error("health ping failed", "request_id", logging.RequestID(c.Request.Context()), "err", err)
			h.resp.Empty(c, http.StatusServiceUnavailable)
			return
		}
	}
	h.resp.Empty(c, http.StatusOK)
}
