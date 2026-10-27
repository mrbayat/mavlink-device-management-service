package response

import "github.com/gin-gonic/gin"

// Responder writes empty HTTP statuses.
type Responder struct{}

// New returns a responder.
func New() Responder { return Responder{} }

// Empty writes status with no body.
func (Responder) Empty(c *gin.Context, status int) {
	c.AbortWithStatus(status)
}

// JSON writes status and a JSON body.
func (Responder) JSON(c *gin.Context, status int, body any) {
	c.JSON(status, body)
}
