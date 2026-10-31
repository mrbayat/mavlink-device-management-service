package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appsoftwarepackage "mavlink-device-management-service/internal/application/softwarepackage"
	"mavlink-device-management-service/internal/domain"
	pkg "mavlink-device-management-service/internal/domain/softwarepackage"
	"mavlink-device-management-service/internal/domain/user"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/handler"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

func TestSoftwarePackagesCreate_Created(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	h := handler.NewSoftwarePackages(svc, response.New())

	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	_ = w.WriteField("name", "agent")
	_ = w.WriteField("description", "build")
	_ = w.WriteField("software_type", "AGENT")
	_ = w.WriteField("os_type", "LINUX")
	_ = w.WriteField("version", "1.0.0")
	part, err := w.CreateFormFile("file", "agent.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("payload")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/management/v1/software-packages", body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{
		UserID: actor,
		Role:   user.RoleAdmin,
	}))
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.Create(c)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.SoftwarePackageResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "agent" || got.SoftwareType != "AGENT" || got.OSType != "LINUX" || got.Version != "1.0.0" {
		t.Fatalf("response: %+v", got)
	}
	if got.OriginalFilename != "agent.bin" || got.FileSize != 7 || got.Checksum == "" {
		t.Fatalf("file meta: %+v", got)
	}
	if got.CreatedBy != actor.String() {
		t.Fatalf("created_by=%q", got.CreatedBy)
	}
	if bytes.Contains(rec.Body.Bytes(), []byte(`"binary`)) {
		t.Fatalf("response must not include binary: %s", rec.Body.String())
	}
}

func TestSoftwarePackagesCreate_Conflict(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	h := handler.NewSoftwarePackages(svc, response.New())

	createOnce := func() *httptest.ResponseRecorder {
		body := &bytes.Buffer{}
		w := multipart.NewWriter(body)
		_ = w.WriteField("name", "agent")
		_ = w.WriteField("software_type", "AGENT")
		_ = w.WriteField("os_type", "LINUX")
		_ = w.WriteField("version", "1.0.0")
		part, err := w.CreateFormFile("file", "agent.bin")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write([]byte("payload"))
		_ = w.Close()
		req := httptest.NewRequest(http.MethodPost, "/api/management/v1/software-packages", body)
		req.Header.Set("Content-Type", w.FormDataContentType())
		req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{
			UserID: actor,
			Role:   user.RoleAdmin,
		}))
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = req
		h.Create(c)
		return rec
	}

	if rec := createOnce(); rec.Code != http.StatusCreated {
		t.Fatalf("first status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec := createOnce()
	if rec.Code != http.StatusConflict || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

type memPackages struct {
	byKey map[string]pkg.Package
}

func (m *memPackages) Create(_ context.Context, p pkg.Package) error {
	key := string(p.SoftwareType) + "|" + string(p.OSType) + "|" + p.Version
	if _, ok := m.byKey[key]; ok {
		return domain.ErrSoftwarePackageConflict
	}
	m.byKey[key] = p
	return nil
}
