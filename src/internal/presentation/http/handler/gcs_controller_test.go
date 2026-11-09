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
	appgcscontroller "mavlink-device-management-service/internal/application/gcscontroller"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	domgcscontroller "mavlink-device-management-service/internal/domain/gcscontroller"
	dompresence "mavlink-device-management-service/internal/domain/presence"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

func TestGCSControllersCreate_UsesPrincipal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newGCSControllersHandler(t)
	r := gin.New()
	r.POST("/gcs-controllers", h.Create)
	w := postJSON(r, "/gcs-controllers", `{"display_name":"ctrl-1","description":"note","ip":"192.168.1.10","port":14550}`, testActor)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body dto.GCSControllerResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.DisplayName != "ctrl-1" || body.Description != "note" {
		t.Fatalf("body=%+v", body)
	}
	if body.IP != "192.168.1.10" || body.Port != 14550 {
		t.Fatalf("listen=%s:%d", body.IP, body.Port)
	}
	if body.IdentifierID != domgcscontroller.MinIdentifierID || body.Status != string(domgcscontroller.StatusActive) {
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

func TestGCSControllersCreate_RejectsUnknownField(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newGCSControllersHandler(t)
	r := gin.New()
	r.POST("/gcs-controllers", h.Create)
	w := postJSON(r, "/gcs-controllers", `{"display_name":"ctrl-1","ip":"192.168.1.10","port":14550,"identifier_id":1}`, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestGCSControllersList_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now().UTC()
	repo := &memGCSControllersRepo{rows: []storedGCSControllerRow{{
		controller: domgcscontroller.Controller{
			DisplayName:  "ctrl-1",
			Status:       domgcscontroller.StatusActive,
			IdentifierID: domgcscontroller.MinIdentifierID,
			Fingerprint:  strings.Repeat("ab", 32),
			NotBefore:    now.Add(-time.Hour),
			NotAfter:     now.AddDate(0, 0, 10),
			CreatedBy:    testActor,
			UpdatedBy:    testActor,
		},
	}}}
	h := NewGCSControllers(
		appgcscontroller.NewService(repo, &memIdentifierCounters{next: domgcscontroller.MinIdentifierID}, &memCASource{}, appcert.NewIssuer(), mustSettingsCipher(t), memTx{}),
		response.New(),
		config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100},
	)
	req := httptest.NewRequest(http.MethodGet, "/gcs-controllers?status=ACTIVE&display_name=ctrl&identifier_id=1000&limit=10&page=1", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.GCSControllerListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Limit != 10 || got.Page != 1 || got.Count != 1 || len(got.Items) != 1 {
		t.Fatalf("list=%+v", got)
	}
	if got.Items[0].DisplayName != "ctrl-1" || got.Items[0].DaysUntilExpiry < 9 {
		t.Fatalf("item=%+v", got.Items[0])
	}
	if got.Items[0].Presence == nil || got.Items[0].Presence.Online {
		t.Fatalf("presence=%+v", got.Items[0].Presence)
	}
	if strings.Contains(rec.Body.String(), "material_enc") {
		t.Fatalf("list must omit material: %s", rec.Body.String())
	}
}

func TestGCSControllersList_RejectsBadOnline(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newGCSControllersHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/gcs-controllers?online=maybe", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusBadRequest || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestGCSControllersList_OnlineFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	session := uuid.Must(uuid.NewV7())
	now := time.Now().UTC()
	repo := &memGCSControllersRepo{rows: []storedGCSControllerRow{
		{controller: domgcscontroller.Controller{
			ID: uuid.Must(uuid.NewV7()), DisplayName: "offline-ctrl", Status: domgcscontroller.StatusActive,
			IdentifierID: 1000, Fingerprint: strings.Repeat("ab", 32),
			NotBefore: now.Add(-time.Hour), NotAfter: now.AddDate(0, 0, 10),
			CreatedBy: testActor, UpdatedBy: testActor,
		}},
		{controller: domgcscontroller.Controller{
			ID: uuid.Must(uuid.NewV7()), DisplayName: "online-ctrl", Status: domgcscontroller.StatusActive,
			IdentifierID: 1001, Fingerprint: strings.Repeat("cd", 32),
			NotBefore: now.Add(-time.Hour), NotAfter: now.AddDate(0, 0, 10),
			CreatedBy: testActor, UpdatedBy: testActor,
			Presence: &dompresence.EndpointStatus{
				Online: true, CurrentSessionID: &session, UpdatedAt: now,
			},
		}},
	}}
	h := NewGCSControllers(
		appgcscontroller.NewService(repo, &memIdentifierCounters{next: domgcscontroller.MinIdentifierID}, &memCASource{}, appcert.NewIssuer(), mustSettingsCipher(t), memTx{}),
		response.New(),
		config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100},
	)
	req := httptest.NewRequest(http.MethodGet, "/gcs-controllers?online=true&limit=20&page=1", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.GCSControllerListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 || got.Items[0].DisplayName != "online-ctrl" {
		t.Fatalf("items=%+v", got.Items)
	}
	if got.Items[0].Presence == nil || !got.Items[0].Presence.Online {
		t.Fatalf("presence=%+v", got.Items[0].Presence)
	}
}

func TestGCSControllersList_RejectsBadPage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newGCSControllersHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/gcs-controllers?page=0", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusBadRequest || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestGCSControllersList_RejectsBadIdentifierID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newGCSControllersHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/gcs-controllers?identifier_id=abc", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusBadRequest || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestGCSControllersGet_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newGCSControllersHandler(t)
	r := gin.New()
	r.POST("/gcs-controllers", h.Create)
	r.GET("/gcs-controllers/:id", h.Get)
	id := mustCreateGCSControllerID(t, r)
	req := httptest.NewRequest(http.MethodGet, "/gcs-controllers/"+id, nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.GCSControllerResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != id || got.DisplayName != "ctrl-1" || got.IdentifierID != domgcscontroller.MinIdentifierID {
		t.Fatalf("got=%+v", got)
	}
	if strings.Contains(rec.Body.String(), "material_enc") || strings.Contains(rec.Body.String(), `"certificate"`) {
		t.Fatalf("must omit material: %s", rec.Body.String())
	}
}

func TestGCSControllersGet_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newGCSControllersHandler(t)
	r := gin.New()
	r.GET("/gcs-controllers/:id", h.Get)
	req := httptest.NewRequest(http.MethodGet, "/gcs-controllers/01900000-0000-7000-8000-0000000000ff", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestGCSControllersGetMaterial_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newGCSControllersHandler(t)
	r := gin.New()
	r.POST("/gcs-controllers", h.Create)
	r.GET("/gcs-controllers/:id/material", h.GetMaterial)
	id := mustCreateGCSControllerID(t, r)
	req := httptest.NewRequest(http.MethodGet, "/gcs-controllers/"+id+"/material", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.GCSControllerMaterialResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != id || got.Certificate == "" || got.PrivateKey == "" || got.Fingerprint == "" {
		t.Fatalf("got=%+v", got)
	}
	if !strings.Contains(got.Certificate, "BEGIN CERTIFICATE") || !strings.Contains(got.PrivateKey, "BEGIN") {
		t.Fatalf("pem=%+v", got)
	}
}

func TestGCSControllersGetMaterial_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newGCSControllersHandler(t)
	r := gin.New()
	r.GET("/gcs-controllers/:id/material", h.GetMaterial)
	req := httptest.NewRequest(http.MethodGet, "/gcs-controllers/01900000-0000-7000-8000-0000000000ff/material", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestGCSControllersUpdate_OK(t *testing.T) {
	r := newGCSControllerUpdateRouter(t)
	id := mustCreateGCSControllerID(t, r)
	w := putJSON(r, "/gcs-controllers/"+id, `{"display_name":"ctrl-2","description":"note","ip":"10.0.0.5","port":5760}`, testActor)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var got dto.GCSControllerResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "ctrl-2" || got.Description != "note" {
		t.Fatalf("got=%+v", got)
	}
	if got.IP != "10.0.0.5" || got.Port != 5760 {
		t.Fatalf("listen=%s:%d", got.IP, got.Port)
	}
	if got.Status != string(domgcscontroller.StatusActive) || got.Fingerprint == "" {
		t.Fatalf("immutable=%+v", got)
	}
}

func TestGCSControllersUpdate_RejectsUnknownField(t *testing.T) {
	r := newGCSControllerUpdateRouter(t)
	w := putJSON(r, "/gcs-controllers/"+mustCreateGCSControllerID(t, r), `{"display_name":"ctrl-2","ip":"10.0.0.5","port":5760,"status":"ACTIVE"}`, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestGCSControllersUpdate_RejectsLongDisplayName(t *testing.T) {
	r := newGCSControllerUpdateRouter(t)
	body := `{"display_name":"` + strings.Repeat("n", 51) + `","ip":"192.168.1.10","port":14550}`
	w := putJSON(r, "/gcs-controllers/"+mustCreateGCSControllerID(t, r), body, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func newGCSControllerUpdateRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	h := newGCSControllersHandler(t)
	r := gin.New()
	r.POST("/gcs-controllers", h.Create)
	r.PUT("/gcs-controllers/:id", h.Update)
	return r
}

func TestGCSControllersDeactivateActivate_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newGCSControllersHandler(t)
	r := gin.New()
	r.POST("/gcs-controllers", h.Create)
	r.POST("/gcs-controllers/:id/deactivate", h.Deactivate)
	r.POST("/gcs-controllers/:id/activate", h.Activate)
	id := mustCreateGCSControllerID(t, r)

	w := postJSON(r, "/gcs-controllers/"+id+"/deactivate", "", testActor)
	if w.Code != http.StatusOK {
		t.Fatalf("deactivate status=%d body=%s", w.Code, w.Body.String())
	}
	var inactive dto.GCSControllerResponse
	if err := json.Unmarshal(w.Body.Bytes(), &inactive); err != nil {
		t.Fatal(err)
	}
	if inactive.Status != string(domgcscontroller.StatusInactive) || inactive.DeactivatedAt == nil || inactive.DeactivatedBy == nil {
		t.Fatalf("inactive=%+v", inactive)
	}

	w = postJSON(r, "/gcs-controllers/"+id+"/activate", "", testActor)
	if w.Code != http.StatusOK {
		t.Fatalf("activate status=%d body=%s", w.Code, w.Body.String())
	}
	var active dto.GCSControllerResponse
	if err := json.Unmarshal(w.Body.Bytes(), &active); err != nil {
		t.Fatal(err)
	}
	if active.Status != string(domgcscontroller.StatusActive) || active.DeactivatedAt != nil || active.DeactivatedBy != nil {
		t.Fatalf("active=%+v", active)
	}
}

func TestGCSControllersActivate_Conflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newGCSControllersHandler(t)
	r := gin.New()
	r.POST("/gcs-controllers", h.Create)
	r.POST("/gcs-controllers/:id/activate", h.Activate)
	w := postJSON(r, "/gcs-controllers/"+mustCreateGCSControllerID(t, r)+"/activate", "", testActor)
	if w.Code != http.StatusConflict || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestGCSControllersDelete_NoContent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newGCSControllersHandler(t)
	r := gin.New()
	r.POST("/gcs-controllers", h.Create)
	r.DELETE("/gcs-controllers/:id", h.Delete)
	id := mustCreateGCSControllerID(t, r)
	w := deleteJSON(r, "/gcs-controllers/"+id, testActor)
	if w.Code != http.StatusNoContent || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
	w = deleteJSON(r, "/gcs-controllers/"+id, testActor)
	if w.Code != http.StatusNotFound || w.Body.Len() != 0 {
		t.Fatalf("second delete status=%d body=%q", w.Code, w.Body.String())
	}
}

func mustCreateGCSControllerID(t *testing.T, r http.Handler) string {
	t.Helper()
	w := postJSON(r, "/gcs-controllers", `{"display_name":"ctrl-1","ip":"192.168.1.10","port":14550}`, testActor)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	var body dto.GCSControllerResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.ID
}

func newGCSControllersHandler(t *testing.T) *GCSControllers {
	t.Helper()
	issued, err := appcert.NewIssuer().IssueCA()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	return NewGCSControllers(appgcscontroller.NewService(
		&memGCSControllersRepo{},
		&memIdentifierCounters{next: domgcscontroller.MinIdentifierID},
		&memCASource{settings: domsettings.Settings{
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
		mustSettingsCipher(t),
		memTx{},
	), response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100})
}

type storedGCSControllerRow struct {
	controller  domgcscontroller.Controller
	materialEnc []byte
	encKeyID    string
}

type memGCSControllersRepo struct {
	rows []storedGCSControllerRow
}

func (m *memGCSControllersRepo) Create(_ context.Context, controller domgcscontroller.Controller, materialEnc []byte, encKeyID string) error {
	m.rows = append(m.rows, storedGCSControllerRow{
		controller:  controller,
		materialEnc: append([]byte(nil), materialEnc...),
		encKeyID:    encKeyID,
	})
	return nil
}

func (m *memGCSControllersRepo) Update(_ context.Context, controller domgcscontroller.Controller) error {
	for i, row := range m.rows {
		if row.controller.ID == controller.ID && row.controller.DeletedAt == nil {
			m.rows[i].controller = controller
			return nil
		}
	}
	return domain.ErrGCSControllerNotFound
}

func (m *memGCSControllersRepo) Get(_ context.Context, id uuid.UUID) (domgcscontroller.Controller, error) {
	for _, row := range m.rows {
		if row.controller.ID == id && row.controller.DeletedAt == nil {
			return row.controller, nil
		}
	}
	return domgcscontroller.Controller{}, domain.ErrGCSControllerNotFound
}

func (m *memGCSControllersRepo) GetMaterial(_ context.Context, id uuid.UUID) (domgcscontroller.Controller, []byte, string, error) {
	for _, row := range m.rows {
		if row.controller.ID == id && row.controller.DeletedAt == nil {
			return row.controller, append([]byte(nil), row.materialEnc...), row.encKeyID, nil
		}
	}
	return domgcscontroller.Controller{}, nil, "", domain.ErrGCSControllerNotFound
}

func (m *memGCSControllersRepo) List(_ context.Context, filter domgcscontroller.ListFilter) ([]domgcscontroller.Controller, int, error) {
	var out []domgcscontroller.Controller
	for _, row := range m.rows {
		if row.controller.DeletedAt != nil {
			continue
		}
		if filter.Status != "" && row.controller.Status != filter.Status {
			continue
		}
		if filter.DisplayName != "" && !strings.Contains(row.controller.DisplayName, filter.DisplayName) {
			continue
		}
		if filter.IdentifierID > 0 && row.controller.IdentifierID != filter.IdentifierID {
			continue
		}
		online := row.controller.Presence != nil && row.controller.Presence.Online
		if filter.Online != nil && *filter.Online != online {
			continue
		}
		item := row.controller
		if item.Presence == nil {
			item.Presence = &dompresence.EndpointStatus{Online: false}
		}
		out = append(out, item)
	}
	return out, len(out), nil
}

func (m *memGCSControllersRepo) ListAll(context.Context) ([]domgcscontroller.Controller, error) {
	var out []domgcscontroller.Controller
	for _, row := range m.rows {
		if row.controller.DeletedAt != nil {
			continue
		}
		out = append(out, row.controller)
	}
	return out, nil
}
