package handler

import (
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	appsoftwarepackage "mavlink-device-management-service/internal/application/softwarepackage"
	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/infrastructure/logging"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/errmap"
	"mavlink-device-management-service/internal/presentation/http/response"
)

const (
	defaultBinaryContentType = "application/octet-stream"
	// formOverhead leaves room for multipart boundaries and text fields.
	formOverhead = 64 * 1024
)

// SoftwarePackages serves the software package HTTP routes.
type SoftwarePackages struct {
	app  *appsoftwarepackage.Service
	resp response.Responder
}

// NewSoftwarePackages wires the use case supplied by composition.
func NewSoftwarePackages(app *appsoftwarepackage.Service, resp response.Responder) *SoftwarePackages {
	return &SoftwarePackages{app: app, resp: resp}
}

// Create handles POST /api/management/v1/software-packages (multipart/form-data).
func (h *SoftwarePackages) Create(c *gin.Context) {
	actor, ok := actorFrom(c, h.resp)
	if !ok {
		return
	}
	maxBytes := h.app.MaxUploadBytes()
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+formOverhead)
	if err := c.Request.ParseMultipartForm(maxBytes); err != nil {
		h.fail(c, mapMultipartError(err))
		return
	}
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		h.fail(c, domain.ErrInvalidSoftwarePackageBinary)
		return
	}
	defer file.Close()

	binary, err := readUpload(file, maxBytes)
	if err != nil {
		h.fail(c, err)
		return
	}

	contentType := strings.TrimSpace(header.Header.Get("Content-Type"))
	if contentType == "" {
		contentType = defaultBinaryContentType
	}

	got, err := h.app.Create(c.Request.Context(), actor, appsoftwarepackage.CreateInput{
		Name:             c.Request.FormValue("name"),
		Description:      c.Request.FormValue("description"),
		SoftwareType:     c.Request.FormValue("software_type"),
		OSType:           c.Request.FormValue("os_type"),
		Version:          c.Request.FormValue("version"),
		BinaryData:       binary,
		OriginalFilename: header.Filename,
		ContentType:      contentType,
	})
	if err != nil {
		h.fail(c, err)
		return
	}
	h.logOK(c, http.StatusCreated, got.ID.String())
	h.resp.JSON(c, http.StatusCreated, dto.FromSoftwarePackage(got))
}

func readUpload(file multipart.File, maxBytes int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, domain.ErrSoftwarePackageTooLarge
	}
	if len(data) == 0 {
		return nil, domain.ErrInvalidSoftwarePackageBinary
	}
	return data, nil
}

func mapMultipartError(err error) error {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) || errors.Is(err, multipart.ErrMessageTooLarge) {
		return domain.ErrSoftwarePackageTooLarge
	}
	return domain.ErrInvalidSoftwarePackageBinary
}

func (h *SoftwarePackages) logOK(c *gin.Context, status int, packageID string) {
	slog.Info("http",
		"method", c.Request.Method,
		"path", c.FullPath(),
		"status", status,
		"request_id", logging.RequestID(c.Request.Context()),
		"package_id", packageID,
	)
}

func (h *SoftwarePackages) fail(c *gin.Context, err error) {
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
