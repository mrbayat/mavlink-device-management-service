package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

func principalFrom(c *gin.Context, resp response.Responder) (middleware.Principal, bool) {
	p, err := middleware.RequirePrincipal(c.Request.Context())
	if err != nil {
		resp.Empty(c, http.StatusInternalServerError)
		return middleware.Principal{}, false
	}
	return p, true
}

func actorFrom(c *gin.Context, resp response.Responder) (uuid.UUID, bool) {
	p, ok := principalFrom(c, resp)
	return p.UserID, ok
}
