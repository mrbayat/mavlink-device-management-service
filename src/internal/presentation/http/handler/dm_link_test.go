package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appcert "mavlink-device-management-service/internal/application/cert"
	appdmlink "mavlink-device-management-service/internal/application/dmlink"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

const dmLinkTestSettingsKey = "NS9ovLXNR9SdM9eG8X0ypnX9Bf/Fl/HCVNekn4RgoBw="

func TestDMLinksCreate_UsesPrincipal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDMLinksHandler(t)
	r := gin.New()
	r.POST("/dm-links", h.Create)
	w := postJSON(r, "/dm-links", `{"display_name":"link-1","description":"note"}`, testActor)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body dto.DMLinkResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.DisplayName != "link-1" || body.Description != "note" {
		t.Fatalf("body=%+v", body)
	}
	if body.IdentifierID != domdmlink.MinIdentifierID || body.Status != string(domdmlink.StatusActive) {
		t.Fatalf("body=%+v", body)
	}
	if body.Fingerprint == "" || body.CreatedBy != testActor.String() {
		t.Fatalf("body=%+v", body)
	}
	if body.DaysUntilExpiry < 0 {
		t.Fatalf("days_until_expiry=%d", body.DaysUntilExpiry)
	}
	raw := w.Body.String()
	for _, banned := range []string{`"certificate"`, `"private_key"`, `"material_enc"`, `"enc_key_id"`} {
		if strings.Contains(raw, banned) {
			t.Fatalf("must not include %s: %s", banned, raw)
		}
	}
}

func TestDMLinksCreate_RejectsUnknownField(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDMLinksHandler(t)
	r := gin.New()
	r.POST("/dm-links", h.Create)
	w := postJSON(r, "/dm-links", `{"display_name":"link-1","identifier_id":1000}`, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDMLinksList_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now().UTC()
	repo := &memDMLinksRepo{rows: []domdmlink.Link{{
		DisplayName:  "link-1",
		Status:       domdmlink.StatusActive,
		IdentifierID: 1000,
		Fingerprint:  strings.Repeat("ab", 32),
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.AddDate(0, 0, 10),
		CreatedBy:    testActor,
		UpdatedBy:    testActor,
	}}}
	h := NewDMLinks(
		appdmlink.NewService(repo, &memIdentifierCounters{next: domdmlink.MinIdentifierID}, &memDMLinkCASource{}, appcert.NewIssuer(), mustDMLinkCipher(t), memDMLinkTx{}),
		response.New(),
		config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100},
	)
	req := httptest.NewRequest(http.MethodGet, "/dm-links?status=ACTIVE&display_name=link&identifier_id=1000&limit=10&page=1", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.DMLinkListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Limit != 10 || got.Page != 1 || len(got.Items) != 1 {
		t.Fatalf("list=%+v", got)
	}
	if got.Items[0].DisplayName != "link-1" || got.Items[0].DaysUntilExpiry < 9 {
		t.Fatalf("item=%+v", got.Items[0])
	}
	if strings.Contains(rec.Body.String(), "material_enc") {
		t.Fatalf("list must omit material: %s", rec.Body.String())
	}
}

func TestDMLinksList_RejectsBadPage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDMLinksHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/dm-links?page=0", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusBadRequest || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestDMLinksList_RejectsBadIdentifierID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDMLinksHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/dm-links?identifier_id=abc", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusBadRequest || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestDMLinksGet_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDMLinksHandler(t)
	r := gin.New()
	r.POST("/dm-links", h.Create)
	r.GET("/dm-links/:id", h.Get)
	id := mustCreateDMLinkID(t, r)
	req := httptest.NewRequest(http.MethodGet, "/dm-links/"+id, nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.DMLinkResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != id || got.DisplayName != "link-1" || got.IdentifierID != domdmlink.MinIdentifierID {
		t.Fatalf("got=%+v", got)
	}
	if strings.Contains(rec.Body.String(), "material_enc") || strings.Contains(rec.Body.String(), `"certificate"`) {
		t.Fatalf("must omit material: %s", rec.Body.String())
	}
}

func TestDMLinksGet_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDMLinksHandler(t)
	r := gin.New()
	r.GET("/dm-links/:id", h.Get)
	req := httptest.NewRequest(http.MethodGet, "/dm-links/01900000-0000-7000-8000-0000000000ff", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestDMLinksUpdate_OK(t *testing.T) {
	r := newDMLinkUpdateRouter(t)
	id := mustCreateDMLinkID(t, r)
	w := putJSON(r, "/dm-links/"+id, `{"display_name":"link-2","description":"note"}`, testActor)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var got dto.DMLinkResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "link-2" || got.Description != "note" {
		t.Fatalf("got=%+v", got)
	}
	if got.Status != string(domdmlink.StatusActive) || got.Fingerprint == "" {
		t.Fatalf("immutable=%+v", got)
	}
}

func TestDMLinksUpdate_RejectsUnknownField(t *testing.T) {
	r := newDMLinkUpdateRouter(t)
	w := putJSON(r, "/dm-links/"+mustCreateDMLinkID(t, r), `{"display_name":"link-2","status":"ACTIVE"}`, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDMLinksUpdate_RejectsLongDisplayName(t *testing.T) {
	r := newDMLinkUpdateRouter(t)
	body := `{"display_name":"` + strings.Repeat("n", 51) + `"}`
	w := putJSON(r, "/dm-links/"+mustCreateDMLinkID(t, r), body, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func newDMLinkUpdateRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	h := newDMLinksHandler(t)
	r := gin.New()
	r.POST("/dm-links", h.Create)
	r.PUT("/dm-links/:id", h.Update)
	return r
}

func TestDMLinksDeactivateActivate_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDMLinksHandler(t)
	r := gin.New()
	r.POST("/dm-links", h.Create)
	r.POST("/dm-links/:id/deactivate", h.Deactivate)
	r.POST("/dm-links/:id/activate", h.Activate)
	id := mustCreateDMLinkID(t, r)

	w := postJSON(r, "/dm-links/"+id+"/deactivate", "", testActor)
	if w.Code != http.StatusOK {
		t.Fatalf("deactivate status=%d body=%s", w.Code, w.Body.String())
	}
	var inactive dto.DMLinkResponse
	if err := json.Unmarshal(w.Body.Bytes(), &inactive); err != nil {
		t.Fatal(err)
	}
	if inactive.Status != string(domdmlink.StatusInactive) || inactive.DeactivatedAt == nil || inactive.DeactivatedBy == nil {
		t.Fatalf("inactive=%+v", inactive)
	}

	w = postJSON(r, "/dm-links/"+id+"/activate", "", testActor)
	if w.Code != http.StatusOK {
		t.Fatalf("activate status=%d body=%s", w.Code, w.Body.String())
	}
	var active dto.DMLinkResponse
	if err := json.Unmarshal(w.Body.Bytes(), &active); err != nil {
		t.Fatal(err)
	}
	if active.Status != string(domdmlink.StatusActive) || active.DeactivatedAt != nil || active.DeactivatedBy != nil {
		t.Fatalf("active=%+v", active)
	}
}

func TestDMLinksActivate_Conflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDMLinksHandler(t)
	r := gin.New()
	r.POST("/dm-links", h.Create)
	r.POST("/dm-links/:id/activate", h.Activate)
	w := postJSON(r, "/dm-links/"+mustCreateDMLinkID(t, r)+"/activate", "", testActor)
	if w.Code != http.StatusConflict || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDMLinksDelete_NoContent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newDMLinksHandler(t)
	r := gin.New()
	r.POST("/dm-links", h.Create)
	r.DELETE("/dm-links/:id", h.Delete)
	id := mustCreateDMLinkID(t, r)
	w := deleteJSON(r, "/dm-links/"+id, testActor)
	if w.Code != http.StatusNoContent || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
	w = deleteJSON(r, "/dm-links/"+id, testActor)
	if w.Code != http.StatusNotFound || w.Body.Len() != 0 {
		t.Fatalf("second delete status=%d body=%q", w.Code, w.Body.String())
	}
}

func mustCreateDMLinkID(t *testing.T, r http.Handler) string {
	t.Helper()
	w := postJSON(r, "/dm-links", `{"display_name":"link-1"}`, testActor)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	var body dto.DMLinkResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.ID
}

func newDMLinksHandler(t *testing.T) *DMLinks {
	t.Helper()
	issued, err := appcert.NewIssuer().IssueCA()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	return NewDMLinks(appdmlink.NewService(
		&memDMLinksRepo{},
		&memIdentifierCounters{next: domdmlink.MinIdentifierID},
		&memDMLinkCASource{settings: domsettings.Settings{
			CA: domsettings.CAConfig{
				Certificate: issued.Certificate,
				PrivateKey:  issued.PrivateKey,
				Fingerprint: issued.Fingerprint,
				NotBefore:   issued.NotBefore,
				NotAfter:    issued.NotAfter,
			},
			CreatedAt: now,
			UpdatedAt: now,
		}},
		appcert.NewIssuer(),
		mustDMLinkCipher(t),
		memDMLinkTx{},
	), response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
}

func mustDMLinkCipher(t *testing.T) *appcrypto.SettingsCipher {
	t.Helper()
	cipher, err := appcrypto.NewSettingsCipher(dmLinkTestSettingsKey, "v1")
	if err != nil {
		t.Fatal(err)
	}
	return cipher
}

type memDMLinksRepo struct {
	rows []domdmlink.Link
}

func (m *memDMLinksRepo) Create(_ context.Context, link domdmlink.Link, _ []byte, _ string) error {
	m.rows = append(m.rows, link)
	return nil
}

func (m *memDMLinksRepo) Update(_ context.Context, link domdmlink.Link) error {
	for i, row := range m.rows {
		if row.ID == link.ID && row.DeletedAt == nil {
			m.rows[i] = link
			return nil
		}
	}
	return domain.ErrDMLinkNotFound
}

func (m *memDMLinksRepo) Get(_ context.Context, id uuid.UUID) (domdmlink.Link, error) {
	for _, row := range m.rows {
		if row.ID == id && row.DeletedAt == nil {
			return row, nil
		}
	}
	return domdmlink.Link{}, domain.ErrDMLinkNotFound
}

func (m *memDMLinksRepo) List(_ context.Context, filter domdmlink.ListFilter) ([]domdmlink.Link, error) {
	var out []domdmlink.Link
	for _, row := range m.rows {
		if row.DeletedAt != nil {
			continue
		}
		if filter.Status != "" && row.Status != filter.Status {
			continue
		}
		if filter.DisplayName != "" && !strings.Contains(row.DisplayName, filter.DisplayName) {
			continue
		}
		if filter.IdentifierID > 0 && row.IdentifierID != filter.IdentifierID {
			continue
		}
		out = append(out, row)
	}
	return out, nil
}

type memIdentifierCounters struct {
	next int64
}

func (m *memIdentifierCounters) Next(context.Context, string) (int64, error) {
	return m.next, nil
}

type memDMLinkCASource struct {
	settings domsettings.Settings
}

func (m *memDMLinkCASource) GetMaterial(context.Context) (domsettings.Settings, error) {
	return m.settings, nil
}

type memDMLinkTx struct{}

func (memDMLinkTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (memDMLinkTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
