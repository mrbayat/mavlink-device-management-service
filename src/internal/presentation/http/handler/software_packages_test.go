package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appsoftwarepackage "mavlink-device-management-service/internal/application/softwarepackage"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	pkg "mavlink-device-management-service/internal/domain/softwarepackage"
	"mavlink-device-management-service/internal/domain/user"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/handler"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)


func zipBinary(extra string) []byte {
	return append([]byte{0x50, 0x4b, 0x03, 0x04}, []byte(extra)...)
}

func TestSoftwarePackagesCreate_Created(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	h := handler.NewSoftwarePackages(svc, response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})

	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	_ = w.WriteField("name", "agent")
	_ = w.WriteField("description", "build")
	_ = w.WriteField("software_type", "DMLINK")
	_ = w.WriteField("os_type", "LINUX")
	_ = w.WriteField("version", "1.0.0")
	_ = w.WriteField("is_latest", "false")
	part, err := w.CreateFormFile("file", "agent.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(zipBinary("payload")); err != nil {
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
	if got.Name != "agent" || got.SoftwareType != "DMLINK" || got.OSType != "LINUX" || got.Version != "1.0.0" {
		t.Fatalf("response: %+v", got)
	}
	if got.OriginalFilename != "agent.bin" || got.FileFormat != "zip" || got.FileSize != int64(len(zipBinary("payload"))) || got.Checksum == "" {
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
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	h := handler.NewSoftwarePackages(svc, response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})

	createOnce := func() *httptest.ResponseRecorder {
		body := &bytes.Buffer{}
		w := multipart.NewWriter(body)
		_ = w.WriteField("name", "agent")
		_ = w.WriteField("software_type", "DMLINK")
		_ = w.WriteField("os_type", "LINUX")
		_ = w.WriteField("version", "1.0.0")
		_ = w.WriteField("is_latest", "false")
		part, err := w.CreateFormFile("file", "agent.bin")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write(zipBinary("payload"))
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

func TestSoftwarePackagesList_OK(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0",
		IsLatest:   false,
		BinaryData: zipBinary("a"), OriginalFilename: "a.bin", ContentType: "application/octet-stream",
	}); err != nil {
		t.Fatal(err)
	}
	h := handler.NewSoftwarePackages(svc, response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
	req := httptest.NewRequest(http.MethodGet, "/api/management/v1/software-packages?software_type=DMLINK&os_type=LINUX&status=ACTIVE&version=1.0.0&limit=10&page=1", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{
		UserID: actor,
		Role:   user.RoleAdmin,
	}))
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.SoftwarePackageListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Limit != 10 || got.Page != 1 || got.Count != 1 || len(got.Items) != 1 {
		t.Fatalf("list=%+v", got)
	}
	raw := rec.Body.Bytes()
	for _, field := range []string{`"binary`, `"checksum"`, `"original_filename"`, `"description"`} {
		if bytes.Contains(raw, []byte(field)) {
			t.Fatalf("list must not include %s: %s", field, rec.Body.String())
		}
	}
}

type memPackages struct {
	byKey map[string]pkg.Package
	byID  map[uuid.UUID]pkg.Package
}

func (m *memPackages) ensure() {
	if m.byKey == nil {
		m.byKey = map[string]pkg.Package{}
	}
	if m.byID == nil {
		m.byID = map[uuid.UUID]pkg.Package{}
	}
}

func (m *memPackages) Create(_ context.Context, p pkg.Package) error {
	m.ensure()
	key := string(p.SoftwareType) + "|" + string(p.OSType) + "|" + p.Version
	if _, ok := m.byKey[key]; ok {
		return domain.ErrSoftwarePackageConflict
	}
	m.byKey[key] = p
	m.byID[p.ID] = p
	return nil
}

func (m *memPackages) Get(_ context.Context, id uuid.UUID) (pkg.Package, error) {
	m.ensure()
	p, ok := m.byID[id]
	if !ok {
		return pkg.Package{}, domain.ErrSoftwarePackageNotFound
	}
	out := p
	out.BinaryData = nil
	return out, nil
}

func (m *memPackages) GetWithBinary(_ context.Context, id uuid.UUID) (pkg.Package, error) {
	m.ensure()
	p, ok := m.byID[id]
	if !ok {
		return pkg.Package{}, domain.ErrSoftwarePackageNotFound
	}
	return p, nil
}

func (m *memPackages) GetLatestWithBinary(_ context.Context, softwareType pkg.SoftwareType, osType pkg.OSType) (pkg.Package, error) {
	m.ensure()
	for _, p := range m.byKey {
		if p.SoftwareType == softwareType && p.OSType == osType && p.IsLatest && p.Status == pkg.StatusActive {
			return p, nil
		}
	}
	return pkg.Package{}, domain.ErrSoftwarePackageNotFound
}

func (m *memPackages) Update(_ context.Context, p pkg.Package) error {
	m.ensure()
	if _, ok := m.byID[p.ID]; !ok {
		return domain.ErrSoftwarePackageNotFound
	}
	key := string(p.SoftwareType) + "|" + string(p.OSType) + "|" + p.Version
	m.byKey[key] = p
	m.byID[p.ID] = p
	return nil
}

func (m *memPackages) ClearLatest(_ context.Context, softwareType pkg.SoftwareType, osType pkg.OSType) error {
	m.ensure()
	for key, p := range m.byKey {
		if p.SoftwareType == softwareType && p.OSType == osType && p.IsLatest {
			p.IsLatest = false
			m.byKey[key] = p
			m.byID[p.ID] = p
		}
	}
	return nil
}

func (m *memPackages) List(_ context.Context, filter pkg.ListFilter) ([]pkg.Package, int, error) {
	m.ensure()
	out := make([]pkg.Package, 0)
	for _, p := range m.byKey {
		if filter.SoftwareType != "" && p.SoftwareType != filter.SoftwareType {
			continue
		}
		if filter.OSType != "" && p.OSType != filter.OSType {
			continue
		}
		if filter.Version != "" && p.Version != filter.Version {
			continue
		}
		if filter.Status != "" && p.Status != filter.Status {
			continue
		}
		if filter.IsLatest != nil && p.IsLatest != *filter.IsLatest {
			continue
		}
		out = append(out, p)
	}
	return out, len(out), nil
}

func (m *memPackages) Delete(_ context.Context, id uuid.UUID) error {
	m.ensure()
	p, ok := m.byID[id]
	if !ok {
		return domain.ErrSoftwarePackageNotFound
	}
	key := string(p.SoftwareType) + "|" + string(p.OSType) + "|" + p.Version
	delete(m.byKey, key)
	delete(m.byID, id)
	return nil
}

type memTx struct{}

func (memTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (memTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func TestSoftwarePackagesDeactivate_OK(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	created, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0",
		IsLatest:   false,
		BinaryData: zipBinary("a"), OriginalFilename: "a.bin", ContentType: "application/octet-stream",
	})
	if err != nil {
		t.Fatal(err)
	}
	h := handler.NewSoftwarePackages(svc, response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
	r := gin.New()
	r.POST("/api/management/v1/software-packages/:id/deactivate", h.Deactivate)
	req := httptest.NewRequest(http.MethodPost, "/api/management/v1/software-packages/"+created.ID.String()+"/deactivate", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{
		UserID: actor,
		Role:   user.RoleAdmin,
	}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.SoftwarePackageResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Status != "INACTIVE" || got.DeactivatedAt == nil || got.DeactivatedBy == nil {
		t.Fatalf("response=%+v", got)
	}
}

func TestSoftwarePackagesGet_OK(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	created, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", Description: "note", SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0",
		IsLatest:   false,
		BinaryData: zipBinary("payload"), OriginalFilename: "agent.bin", ContentType: "application/octet-stream",
	})
	if err != nil {
		t.Fatal(err)
	}
	h := handler.NewSoftwarePackages(svc, response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
	r := gin.New()
	r.GET("/api/management/v1/software-packages/:id", h.Get)
	req := httptest.NewRequest(http.MethodGet, "/api/management/v1/software-packages/"+created.ID.String(), nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{
		UserID: actor,
		Role:   user.RoleAdmin,
	}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.SoftwarePackageResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "agent" || got.Description != "note" || got.Checksum == "" || got.OriginalFilename != "agent.bin" {
		t.Fatalf("response=%+v", got)
	}
	if bytes.Contains(rec.Body.Bytes(), []byte(`"binary`)) {
		t.Fatalf("must not include binary: %s", rec.Body.String())
	}
}

func TestSoftwarePackagesGet_NotFound(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	missing := uuid.MustParse("01900000-0000-7000-8000-0000000000ff")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	h := handler.NewSoftwarePackages(svc, response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
	r := gin.New()
	r.GET("/api/management/v1/software-packages/:id", h.Get)
	req := httptest.NewRequest(http.MethodGet, "/api/management/v1/software-packages/"+missing.String(), nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{
		UserID: actor,
		Role:   user.RoleAdmin,
	}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestSoftwarePackagesDownload_OK(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	created, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0",
		IsLatest:   false,
		BinaryData: zipBinary("payload"), OriginalFilename: "agent.bin", ContentType: "application/octet-stream",
	})
	if err != nil {
		t.Fatal(err)
	}
	h := handler.NewSoftwarePackages(svc, response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
	r := gin.New()
	r.GET("/api/management/v1/software-packages/:id/download", h.Download)
	req := httptest.NewRequest(http.MethodGet, "/api/management/v1/software-packages/"+created.ID.String()+"/download", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{
		UserID: actor,
		Role:   user.RoleAdmin,
	}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Body.String() != string(zipBinary("payload")) {
		t.Fatalf("body=%q", rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/octet-stream") {
		t.Fatalf("content-type=%q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); cd != `attachment; filename="agent.bin"` {
		t.Fatalf("content-disposition=%q", cd)
	}
}

func TestSoftwarePackagesDownload_InactiveConflict(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	created, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0",
		IsLatest:   false,
		BinaryData: zipBinary("payload"), OriginalFilename: "agent.bin", ContentType: "application/octet-stream",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Deactivate(context.Background(), actor, created.ID); err != nil {
		t.Fatal(err)
	}
	h := handler.NewSoftwarePackages(svc, response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
	r := gin.New()
	r.GET("/api/management/v1/software-packages/:id/download", h.Download)
	req := httptest.NewRequest(http.MethodGet, "/api/management/v1/software-packages/"+created.ID.String()+"/download", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{
		UserID: actor,
		Role:   user.RoleAdmin,
	}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestSoftwarePackagesActivate_OK(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	created, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0",
		IsLatest:   false,
		BinaryData: zipBinary("a"), OriginalFilename: "a.bin", ContentType: "application/octet-stream",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Deactivate(context.Background(), actor, created.ID); err != nil {
		t.Fatal(err)
	}
	h := handler.NewSoftwarePackages(svc, response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
	r := gin.New()
	r.POST("/api/management/v1/software-packages/:id/activate", h.Activate)
	req := httptest.NewRequest(http.MethodPost, "/api/management/v1/software-packages/"+created.ID.String()+"/activate", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{
		UserID: actor,
		Role:   user.RoleAdmin,
	}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.SoftwarePackageResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Status != "ACTIVE" || got.DeactivatedAt != nil || got.DeactivatedBy != nil {
		t.Fatalf("response=%+v", got)
	}
}

func TestSoftwarePackagesDelete_NoContent(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Create(context.Background(), actor, appsoftwarepackage.CreateInput{
		Name: "agent", SoftwareType: "DMLINK", OSType: "LINUX", Version: "1.0.0",
		IsLatest:   false,
		BinaryData: zipBinary("a"), OriginalFilename: "a.bin", ContentType: "application/octet-stream",
	})
	if err != nil {
		t.Fatal(err)
	}
	h := handler.NewSoftwarePackages(svc, response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
	r := gin.New()
	r.DELETE("/api/management/v1/software-packages/:id", h.Delete)
	req := httptest.NewRequest(http.MethodDelete, "/api/management/v1/software-packages/"+got.ID.String(), nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{
		UserID: actor,
		Role:   user.RoleAdmin,
	}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
	if len(repo.byKey) != 0 {
		t.Fatalf("row not deleted: %+v", repo.byKey)
	}
}

func TestSoftwarePackagesDelete_NotFound(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	missing := uuid.MustParse("01900000-0000-7000-8000-0000000000ff")
	repo := &memPackages{byKey: map[string]pkg.Package{}}
	svc, err := appsoftwarepackage.NewService(repo, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	h := handler.NewSoftwarePackages(svc, response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
	r := gin.New()
	r.DELETE("/api/management/v1/software-packages/:id", h.Delete)
	req := httptest.NewRequest(http.MethodDelete, "/api/management/v1/software-packages/"+missing.String(), nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{
		UserID: actor,
		Role:   user.RoleAdmin,
	}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}
