package handler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appsoftwarepackage "mavlink-device-management-service/internal/application/softwarepackage"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	pkg "mavlink-device-management-service/internal/domain/softwarepackage"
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
	list config.ListConfig
}

// NewSoftwarePackages wires the use case supplied by composition.
func NewSoftwarePackages(app *appsoftwarepackage.Service, resp response.Responder, list config.ListConfig) *SoftwarePackages {
	return &SoftwarePackages{app: app, resp: resp, list: list}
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

	isLatest, err := parseRequiredBool(c.Request.FormValue("is_latest"))
	if err != nil {
		h.fail(c, err)
		return
	}
	got, err := h.app.Create(c.Request.Context(), actor, appsoftwarepackage.CreateInput{
		Name:             c.Request.FormValue("name"),
		Description:      c.Request.FormValue("description"),
		SoftwareType:     c.Request.FormValue("software_type"),
		OSType:           c.Request.FormValue("os_type"),
		Version:          c.Request.FormValue("version"),
		IsLatest:         isLatest,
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

// Deactivate handles POST /api/management/v1/software-packages/:id/deactivate.
func (h *SoftwarePackages) Deactivate(c *gin.Context) {
	h.mutateStatus(c, h.app.Deactivate)
}

// Activate handles POST /api/management/v1/software-packages/:id/activate.
func (h *SoftwarePackages) Activate(c *gin.Context) {
	h.mutateStatus(c, h.app.Activate)
}

func (h *SoftwarePackages) mutateStatus(
	c *gin.Context,
	fn func(context.Context, uuid.UUID, uuid.UUID) (pkg.Package, error),
) {
	actor, ok := actorFrom(c, h.resp)
	if !ok {
		return
	}
	id, ok := parsePathID(c)
	if !ok {
		h.resp.Empty(c, http.StatusBadRequest)
		return
	}
	got, err := fn(c.Request.Context(), actor, id)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.logOK(c, http.StatusOK, got.ID.String())
	h.resp.JSON(c, http.StatusOK, dto.FromSoftwarePackage(got))
}

// Download handles GET /api/management/v1/software-packages/:id/download.
func (h *SoftwarePackages) Download(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		h.resp.Empty(c, http.StatusBadRequest)
		return
	}
	got, err := h.app.Download(c.Request.Context(), id)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.logOK(c, http.StatusOK, got.ID.String())
	c.Header("Content-Disposition", contentDispositionAttachment(got.OriginalFilename))
	c.Header("Content-Length", strconv.FormatInt(got.FileSize, 10))
	c.Data(http.StatusOK, got.ContentType, got.BinaryData)
}

func contentDispositionAttachment(filename string) string {
	safe := strings.Map(func(r rune) rune {
		if r == '"' || unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.TrimSpace(filename))
	if safe == "" {
		safe = "download"
	}
	return fmt.Sprintf(`attachment; filename="%s"`, safe)
}

// Delete handles DELETE /api/management/v1/software-packages/:id.
func (h *SoftwarePackages) Delete(c *gin.Context) {
	actor, ok := actorFrom(c, h.resp)
	if !ok {
		return
	}
	id, ok := parsePathID(c)
	if !ok {
		h.resp.Empty(c, http.StatusBadRequest)
		return
	}
	if err := h.app.Delete(c.Request.Context(), actor, id); err != nil {
		h.fail(c, err)
		return
	}
	h.logOK(c, http.StatusNoContent, id.String())
	h.resp.Empty(c, http.StatusNoContent)
}

// Get handles GET /api/management/v1/software-packages/:id.
func (h *SoftwarePackages) Get(c *gin.Context) {
	id, ok := parsePathID(c)
	if !ok {
		h.resp.Empty(c, http.StatusBadRequest)
		return
	}
	got, err := h.app.Get(c.Request.Context(), id)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.FromSoftwarePackage(got))
}

// List handles GET /api/management/v1/software-packages.
func (h *SoftwarePackages) List(c *gin.Context) {
	q, ok := h.parseListQuery(c)
	if !ok {
		h.resp.Empty(c, http.StatusBadRequest)
		return
	}
	items, err := h.app.List(c.Request.Context(), q)
	if err != nil {
		h.fail(c, err)
		return
	}
	h.resp.JSON(c, http.StatusOK, dto.SoftwarePackageListResponse{
		Items: dto.FromSoftwarePackages(items),
		Limit: q.Limit,
		Page:  q.Page,
	})
}

func (h *SoftwarePackages) parseListQuery(c *gin.Context) (appsoftwarepackage.ListInput, bool) {
	in := appsoftwarepackage.ListInput{
		Limit:        h.list.DefaultLimit,
		Page:         h.list.DefaultPage,
		SoftwareType: strings.TrimSpace(c.Query("software_type")),
		OSType:       strings.TrimSpace(c.Query("os_type")),
		Version:      strings.TrimSpace(c.Query("version")),
		Status:       strings.TrimSpace(c.Query("status")),
	}
	if raw := strings.TrimSpace(c.Query("is_latest")); raw != "" {
		v, err := parseRequiredBool(raw)
		if err != nil {
			return appsoftwarepackage.ListInput{}, false
		}
		in.IsLatest = &v
	}
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > h.list.MaxLimit {
			return appsoftwarepackage.ListInput{}, false
		}
		in.Limit = n
	}
	if raw := c.Query("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return appsoftwarepackage.ListInput{}, false
		}
		in.Page = n
	}
	return in, true
}

func parseRequiredBool(raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1":
		return true, nil
	case "false", "0":
		return false, nil
	default:
		return false, domain.ErrInvalidSoftwarePackageIsLatest
	}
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
