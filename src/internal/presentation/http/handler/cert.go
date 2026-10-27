package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	appcert "mavlink-device-management-service/internal/application/cert"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/binding"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

// Certs serves the certificate issuance routes. It does not persist material.
type Certs struct {
	issuer *appcert.Issuer
	resp   response.Responder
}

// NewCerts wires the issuer supplied by composition.
func NewCerts(issuer *appcert.Issuer, resp response.Responder) *Certs {
	return &Certs{issuer: issuer, resp: resp}
}

// IssueCA handles POST /api/management/v1/certs/ca.
func (h *Certs) IssueCA(c *gin.Context) {
	var req dto.IssueCARequest
	if err := binding.StrictDecodeEmptyOrObject(c.Request.Body, &req, binding.MaxCertBodyBytes); err != nil {
		h.fail(c, err)
		return
	}
	issued, err := h.issuer.IssueCA()
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.FromIssued(issued))
}

// IssueClient handles POST /api/management/v1/certs/client.
func (h *Certs) IssueClient(c *gin.Context) {
	var req dto.IssueClientRequest
	if err := binding.StrictDecodeMax(c.Request.Body, &req, binding.MaxCertBodyBytes); err != nil {
		h.fail(c, err)
		return
	}
	issued, err := h.issuer.IssueClient(req.CACertificate, req.CAPrivateKey, req.ID, req.Role)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.FromIssuedClient(issued))
}

// IssueServer handles POST /api/management/v1/certs/server.
func (h *Certs) IssueServer(c *gin.Context) {
	var req dto.IssueServerRequest
	if err := binding.StrictDecodeMax(c.Request.Body, &req, binding.MaxCertBodyBytes); err != nil {
		h.fail(c, err)
		return
	}
	issued, err := h.issuer.IssueServer(req.CACertificate, req.CAPrivateKey, req.DNS)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.FromIssuedServer(issued))
}

func (h *Certs) fail(c *gin.Context, err error) {
	status := errmap.Status(err)
	if status >= http.StatusInternalServerError {
		slog.Error("http",
			"method", c.Request.Method,
			"path", c.FullPath(),
			"status", status,
			"request_id", logging.RequestID(c.Request.Context()),
		)
	}
	h.resp.Empty(c, status)
}
