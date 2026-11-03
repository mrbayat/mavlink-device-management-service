package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func parsePathID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}
