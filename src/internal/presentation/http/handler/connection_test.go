package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appcert "mavlink-device-management-service/internal/application/cert"
	appconnection "mavlink-device-management-service/internal/application/connection"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	domconnection "mavlink-device-management-service/internal/domain/connection"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
	domdrone "mavlink-device-management-service/internal/domain/drone"
	domgcscontroller "mavlink-device-management-service/internal/domain/gcscontroller"
	dompolicy "mavlink-device-management-service/internal/domain/policy"
	dompresence "mavlink-device-management-service/internal/domain/presence"
	domsoftwarepackage "mavlink-device-management-service/internal/domain/softwarepackage"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
	"mavlink-device-management-service/internal/presentation/http/dto"
	"mavlink-device-management-service/internal/presentation/http/middleware"
	"mavlink-device-management-service/internal/presentation/http/response"
)

var (
	connTestDrone = uuid.MustParse("01900000-0000-7000-8000-0000000000b1")
	connTestLink  = uuid.MustParse("01900000-0000-7000-8000-0000000000b2")
	connTestGCS   = uuid.MustParse("01900000-0000-7000-8000-0000000000b3")
)

func TestConnectionsCreate_UsesPrincipal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, repo, _ := newConnectionsHandler(t)
	body := connectionCreateJSON(`"description":"note"`)
	w := postJSON(connectionsRouter(h), "/connections", body, testActor)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var got dto.ConnectionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Description != "note" || got.Status != string(domconnection.StatusActive) {
		t.Fatalf("got=%+v", got)
	}
	if got.DroneID != connTestDrone.String() || got.DMLinkID != connTestLink.String() || got.GCSControllerID != connTestGCS.String() {
		t.Fatalf("got=%+v", got)
	}
	if got.CreatedBy != testActor.String() || got.UpdatedBy != testActor.String() {
		t.Fatalf("actors=%+v", got)
	}
	if len(repo.rows) != 1 {
		t.Fatalf("stored=%+v", repo.rows)
	}
}

func TestConnectionsCreate_RejectsUnknownField(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _, _ := newConnectionsHandler(t)
	body := connectionCreateJSON(`"description":"note"`, `"status":"ACTIVE"`)
	w := postJSON(connectionsRouter(h), "/connections", body, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestConnectionsCreate_PublishPolicy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name      string
		extra     []string
		wantCalls int
	}{
		{name: "true_publishes", extra: []string{`"publish_policy":true`}, wantCalls: 1},
		{name: "omitted_skips", wantCalls: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, _, _ := newConnectionsHandler(t)
			pub := &stubConnPolicyPublisher{}
			h.app.SetPolicyPublisher(pub)
			w := postJSON(connectionsRouter(h), "/connections", connectionCreateJSON(tc.extra...), testActor)
			if w.Code != http.StatusCreated {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
			if pub.calls != tc.wantCalls {
				t.Fatalf("publish calls=%d want %d", pub.calls, tc.wantCalls)
			}
			if tc.wantCalls > 0 && pub.actor != testActor {
				t.Fatalf("actor=%s", pub.actor)
			}
		})
	}
}

func TestConnectionsCreate_DuplicateDMLink_BadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _, _ := newConnectionsHandler(t)
	r := connectionsRouter(h)
	body := connectionCreateJSON()
	if w := postJSON(r, "/connections", body, testActor); w.Code != http.StatusCreated {
		t.Fatalf("first status=%d body=%s", w.Code, w.Body.String())
	}
	w := postJSON(r, "/connections", body, testActor)
	if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestConnectionsCreate_MissingRef_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _, _ := newConnectionsHandler(t)
	missing := uuid.MustParse("01900000-0000-7000-8000-0000000000ff")
	body := `{"drone_id":"` + missing.String() + `","dm_link_id":"` + connTestLink.String() + `","gcs_controller_id":"` + connTestGCS.String() + `"}`
	w := postJSON(connectionsRouter(h), "/connections", body, testActor)
	if w.Code != http.StatusNotFound || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestConnectionsGet_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _, _ := newConnectionsHandler(t)
	r := connectionsRouter(h)
	id := mustCreateConnectionID(t, r)
	req := httptest.NewRequest(http.MethodGet, "/connections/"+id, nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.ConnectionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != id || got.Status != string(domconnection.StatusActive) {
		t.Fatalf("got=%+v", got)
	}
	if got.DroneID != connTestDrone.String() || got.DMLinkID != connTestLink.String() || got.GCSControllerID != connTestGCS.String() {
		t.Fatalf("got=%+v", got)
	}
}

func TestConnectionsGet_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _, _ := newConnectionsHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/connections/01900000-0000-7000-8000-0000000000ff", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	connectionsRouter(h).ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestConnectionsList_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now().UTC()
	session := uuid.Must(uuid.NewV7())
	reason := "stale"
	repo := &memConnectionsRepo{list: []domconnection.ListItem{{
		ID:                        uuid.MustParse("01900000-0000-7000-8000-0000000000c1"),
		DroneID:                   connTestDrone,
		DMLinkID:                  connTestLink,
		GCSControllerID:           connTestGCS,
		Status:                    domconnection.StatusActive,
		PresenceStatus:            domconnection.PresenceStatusPartial,
		CreatedAt:                 now,
		UpdatedAt:                 now,
		DroneDisplayName:          "alpha-1",
		DroneType:                 "VTOL",
		DMLinkDisplayName:         "link-1",
		DMLinkIdentifierID:        1000,
		GCSControllerDisplayName:  "ctrl-1",
		GCSControllerIdentifierID: 1000,
		DMLinkPresence: &dompresence.EndpointStatus{
			Online: true, CurrentSessionID: &session, UpdatedAt: now,
		},
		GCSControllerPresence: &dompresence.EndpointStatus{
			Online: false, LastDisconnectedAt: &now, LastDisconnectReason: &reason, UpdatedAt: now,
		},
	}}}
	h := NewConnections(
		appconnection.NewService(repo, &memConnPackages{}, memConnAgentBinaries{}, memConnDrones{newConnRefStore()}, memConnDMLinks{newConnRefStore()}, memConnGCSControllers{newConnRefStore()}, &memConnCASource{}, mustSettingsCipher(t), &memConnDownloadTokens{}, testConnPackagePolicy()),
		response.New(),
		config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100},
	)
	req := httptest.NewRequest(http.MethodGet, "/connections?limit=10&page=1", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.ConnectionListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Limit != 10 || got.Page != 1 || got.Count != 1 || len(got.Items) != 1 {
		t.Fatalf("list=%+v", got)
	}
	item := got.Items[0]
	if item.DroneDisplayName != "alpha-1" || item.DroneType != "VTOL" || item.DMLinkIdentifierID != 1000 {
		t.Fatalf("item=%+v", item)
	}
	if item.GCSControllerDisplayName != "ctrl-1" || item.DroneID != connTestDrone.String() {
		t.Fatalf("item=%+v", item)
	}
	if item.PresenceStatus != "partial" {
		t.Fatalf("presence_status=%q", item.PresenceStatus)
	}
	if item.DMLinkPresence == nil || !item.DMLinkPresence.Online || item.DMLinkPresence.CurrentSessionID == nil {
		t.Fatalf("dm_link_presence=%+v", item.DMLinkPresence)
	}
	if item.GCSControllerPresence == nil || item.GCSControllerPresence.Online || item.GCSControllerPresence.LastDisconnectReason == nil {
		t.Fatalf("gcs_controller_presence=%+v", item.GCSControllerPresence)
	}
	if !strings.Contains(rec.Body.String(), `"dm_link_presence"`) || !strings.Contains(rec.Body.String(), `"gcs_controller_presence"`) {
		t.Fatalf("body missing presence objects: %s", rec.Body.String())
	}
}

func TestConnectionsList_RejectsBadPresenceStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _, _ := newConnectionsHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/connections?presence_status=maybe", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusBadRequest || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestConnectionsList_RejectsBadDMLinkID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _, _ := newConnectionsHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/connections?dm_link_id=not-a-uuid", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusBadRequest || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestConnectionsList_EndpointIDFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now().UTC()
	session := uuid.Must(uuid.NewV7())
	online := &dompresence.EndpointStatus{Online: true, CurrentSessionID: &session, UpdatedAt: now}
	itemA := presenceListItem("01900000-0000-7000-8000-0000000000c1", domconnection.PresenceStatusOnline, now, online, online)
	itemA.DMLinkID = connTestLink
	itemA.GCSControllerID = connTestGCS
	itemB := presenceListItem("01900000-0000-7000-8000-0000000000c2", domconnection.PresenceStatusOnline, now, online, online)
	itemB.DMLinkID = uuid.MustParse("01900000-0000-7000-8000-0000000000d2")
	itemB.GCSControllerID = uuid.MustParse("01900000-0000-7000-8000-0000000000d3")
	repo := &memConnectionsRepo{list: []domconnection.ListItem{itemA, itemB}}
	h := NewConnections(
		appconnection.NewService(repo, &memConnPackages{}, memConnAgentBinaries{}, memConnDrones{newConnRefStore()}, memConnDMLinks{newConnRefStore()}, memConnGCSControllers{newConnRefStore()}, &memConnCASource{}, mustSettingsCipher(t), &memConnDownloadTokens{}, testConnPackagePolicy()),
		response.New(),
		config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100},
	)
	req := httptest.NewRequest(http.MethodGet, "/connections?dm_link_id="+connTestLink.String()+"&gcs_controller_id="+connTestGCS.String(), nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.ConnectionListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 || got.Items[0].ID != itemA.ID.String() {
		t.Fatalf("items=%+v", got.Items)
	}
}

func TestConnectionsList_PresenceStatusFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now().UTC()
	session := uuid.Must(uuid.NewV7())
	online := &dompresence.EndpointStatus{Online: true, CurrentSessionID: &session, UpdatedAt: now}
	offline := &dompresence.EndpointStatus{Online: false}
	repo := &memConnectionsRepo{list: []domconnection.ListItem{
		presenceListItem("01900000-0000-7000-8000-0000000000c1", domconnection.PresenceStatusOffline, now, offline, offline),
		presenceListItem("01900000-0000-7000-8000-0000000000c2", domconnection.PresenceStatusOnline, now, online, online),
		presenceListItem("01900000-0000-7000-8000-0000000000c3", domconnection.PresenceStatusPartial, now, online, offline),
	}}
	h := NewConnections(
		appconnection.NewService(repo, &memConnPackages{}, memConnAgentBinaries{}, memConnDrones{newConnRefStore()}, memConnDMLinks{newConnRefStore()}, memConnGCSControllers{newConnRefStore()}, &memConnCASource{}, mustSettingsCipher(t), &memConnDownloadTokens{}, testConnPackagePolicy()),
		response.New(),
		config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100},
	)
	req := httptest.NewRequest(http.MethodGet, "/connections?presence_status=online&limit=20&page=1", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.ConnectionListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 || got.Items[0].PresenceStatus != "online" {
		t.Fatalf("items=%+v", got.Items)
	}
	if got.Items[0].DMLinkPresence == nil || !got.Items[0].DMLinkPresence.Online {
		t.Fatalf("dm presence=%+v", got.Items[0].DMLinkPresence)
	}
	if got.Items[0].GCSControllerPresence == nil || !got.Items[0].GCSControllerPresence.Online {
		t.Fatalf("gcs presence=%+v", got.Items[0].GCSControllerPresence)
	}
}

func TestConnectionsList_SortsByPresenceSeverity(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now().UTC()
	older := now.Add(-time.Hour)
	session := uuid.Must(uuid.NewV7())
	online := &dompresence.EndpointStatus{Online: true, CurrentSessionID: &session}
	offline := &dompresence.EndpointStatus{Online: false}
	repo := &memConnectionsRepo{list: []domconnection.ListItem{
		presenceListItem("01900000-0000-7000-8000-0000000000c1", domconnection.PresenceStatusOffline, older, offline, offline),
		presenceListItem("01900000-0000-7000-8000-0000000000c2", domconnection.PresenceStatusOnline, now, online, online),
		presenceListItem("01900000-0000-7000-8000-0000000000c3", domconnection.PresenceStatusPartial, older, online, offline),
	}}
	h := NewConnections(
		appconnection.NewService(repo, &memConnPackages{}, memConnAgentBinaries{}, memConnDrones{newConnRefStore()}, memConnDMLinks{newConnRefStore()}, memConnGCSControllers{newConnRefStore()}, &memConnCASource{}, mustSettingsCipher(t), &memConnDownloadTokens{}, testConnPackagePolicy()),
		response.New(),
		config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100},
	)
	req := httptest.NewRequest(http.MethodGet, "/connections?limit=20&page=1", nil)
	req = req.WithContext(middleware.WithPrincipal(context.Background(), middleware.Principal{UserID: testActor}))
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var got dto.ConnectionListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 3 {
		t.Fatalf("items=%+v", got.Items)
	}
	want := []string{"online", "partial", "offline"}
	for i, status := range want {
		if got.Items[i].PresenceStatus != status {
			t.Fatalf("order[%d]=%q want %q items=%+v", i, got.Items[i].PresenceStatus, status, got.Items)
		}
	}
}

func TestConnectionsList_RejectsBadPage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _, _ := newConnectionsHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/connections?page=0", nil)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	h.List(c)
	if rec.Code != http.StatusBadRequest || rec.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestConnectionsDeactivateActivate_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _, _ := newConnectionsHandler(t)
	r := connectionsRouter(h)
	id := mustCreateConnectionID(t, r)

	w := postJSON(r, "/connections/"+id+"/deactivate", "", testActor)
	if w.Code != http.StatusOK {
		t.Fatalf("deactivate status=%d body=%s", w.Code, w.Body.String())
	}
	var inactive dto.ConnectionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &inactive); err != nil {
		t.Fatal(err)
	}
	if inactive.Status != string(domconnection.StatusInactive) || inactive.DeactivatedAt == nil || inactive.DeactivatedBy == nil {
		t.Fatalf("inactive=%+v", inactive)
	}

	w = postJSON(r, "/connections/"+id+"/activate", "", testActor)
	if w.Code != http.StatusOK {
		t.Fatalf("activate status=%d body=%s", w.Code, w.Body.String())
	}
	var active dto.ConnectionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &active); err != nil {
		t.Fatal(err)
	}
	if active.Status != string(domconnection.StatusActive) || active.DeactivatedAt != nil || active.DeactivatedBy != nil {
		t.Fatalf("active=%+v", active)
	}
}

func TestConnectionsActivate_Conflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _, _ := newConnectionsHandler(t)
	r := connectionsRouter(h)
	w := postJSON(r, "/connections/"+mustCreateConnectionID(t, r)+"/activate", "", testActor)
	if w.Code != http.StatusConflict || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestConnectionsDeactivate_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _, _ := newConnectionsHandler(t)
	w := postJSON(connectionsRouter(h), "/connections/01900000-0000-7000-8000-0000000000ff/deactivate", "", testActor)
	if w.Code != http.StatusNotFound || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestConnectionsCreatePackage_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, pkgs, tokens := newConnectionsPackageHandler(t)
	r := connectionsRouter(h)
	id := mustCreateConnectionID(t, r)
	w := postJSON(r, "/connections/"+id+"/packages", "", testActor)
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var got dto.ConnectionPackageResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	prefix := "http://localhost:8080/api/management/v1/connection-packages/"
	if !strings.HasPrefix(got.URL, prefix) {
		t.Fatalf("got=%+v", got)
	}
	token := strings.TrimPrefix(got.URL, prefix)
	dw := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/connection-packages/"+token, nil)
	r.ServeHTTP(dw, req)
	if dw.Code != http.StatusOK {
		t.Fatalf("download status=%d body=%s", dw.Code, dw.Body.String())
	}
	if dw.Header().Get("Content-Type") != "application/zip" || dw.Body.Len() == 0 {
		t.Fatalf("headers=%v len=%d", dw.Header(), dw.Body.Len())
	}
	if !strings.Contains(dw.Header().Get("Content-Disposition"), "alpha-1 link-1(1000) ctrl-1(1001).zip") {
		t.Fatalf("disposition=%q", dw.Header().Get("Content-Disposition"))
	}
	if len(pkgs.rows) != 1 || !pkgs.rows[0].Used || pkgs.rows[0].UsedAt == nil {
		t.Fatalf("pkgs=%+v", pkgs.rows)
	}
	if len(tokens.rows) != 1 {
		t.Fatalf("tokens=%+v", tokens.rows)
	}
	dw2 := httptest.NewRecorder()
	r.ServeHTTP(dw2, httptest.NewRequest(http.MethodGet, "/connection-packages/"+token, nil))
	if dw2.Code != http.StatusNotFound || dw2.Body.Len() != 0 {
		t.Fatalf("second status=%d body=%q", dw2.Code, dw2.Body.String())
	}
}

func TestConnectionsCreatePackage_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _, _ := newConnectionsHandler(t)
	w := postJSON(connectionsRouter(h), "/connections/01900000-0000-7000-8000-0000000000ff/packages", "", testActor)
	if w.Code != http.StatusNotFound || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestConnectionsDownloadPackage_MissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _, _ := newConnectionsHandler(t)
	w := httptest.NewRecorder()
	connectionsRouter(h).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/connection-packages/01900000-0000-7000-8000-0000000000ff", nil))
	if w.Code != http.StatusNotFound || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func connectionsRouter(h *Connections) *gin.Engine {
	r := gin.New()
	r.GET("/connections", h.List)
	r.POST("/connections", h.Create)
	r.POST("/connections/:id/packages", h.CreatePackage)
	r.GET("/connections/:id", h.Get)
	r.POST("/connections/:id/deactivate", h.Deactivate)
	r.POST("/connections/:id/activate", h.Activate)
	r.GET("/connection-packages/:token", h.DownloadPackage)
	return r
}

func mustCreateConnectionID(t *testing.T, r *gin.Engine) string {
	t.Helper()
	w := postJSON(r, "/connections", connectionCreateJSON(), testActor)
	if w.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", w.Code, w.Body.String())
	}
	var body dto.ConnectionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.ID
}

func connectionCreateJSON(extra ...string) string {
	body := `{"drone_id":"` + connTestDrone.String() + `","dm_link_id":"` + connTestLink.String() + `","gcs_controller_id":"` + connTestGCS.String() + `"`
	for _, field := range extra {
		body += `,` + field
	}
	return body + `}`
}

type stubConnPolicyPublisher struct {
	calls int
	actor uuid.UUID
}

func (s *stubConnPolicyPublisher) Publish(_ context.Context, actor uuid.UUID) (dompolicy.Publication, error) {
	s.calls++
	s.actor = actor
	return dompolicy.Publication{}, nil
}

func newConnectionsHandler(t *testing.T) (*Connections, *memConnectionsRepo, *memConnDownloadTokens) {
	t.Helper()
	repo := &memConnectionsRepo{}
	refs := newConnRefStore()
	tokens := &memConnDownloadTokens{}
	return NewConnections(appconnection.NewService(
		repo,
		&memConnPackages{},
		memConnAgentBinaries{},
		memConnDrones{refs},
		memConnDMLinks{refs},
		memConnGCSControllers{refs},
		&memConnCASource{},
		mustSettingsCipher(t),
		tokens,
		testConnPackagePolicy(),
	), response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100}), repo, tokens
}

func newConnectionsPackageHandler(t *testing.T) (*Connections, *memConnPackages, *memConnDownloadTokens) {
	t.Helper()
	repo := &memConnectionsRepo{}
	pkgs := &memConnPackages{}
	tokens := &memConnDownloadTokens{}
	refs := newConnPackageRefStore(t)
	return NewConnections(appconnection.NewService(
		repo,
		pkgs,
		memConnAgentBinaries{},
		memConnDrones{refs.connRefStore},
		memConnDMLinks{refs.connRefStore},
		memConnGCSControllers{refs.connRefStore},
		&memConnCASource{settings: refs.settings},
		mustSettingsCipher(t),
		tokens,
		testConnPackagePolicy(),
	), response.New(), config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100}), pkgs, tokens
}

func testConnPackagePolicy() appconnection.Policy {
	return appconnection.Policy{
		DownloadURLBase:  "http://localhost:8080/api/management/v1/connection-packages",
		DownloadTokenTTL: time.Hour,
		Agent: appconnection.AgentPaths{
			CAFile:                "/etc/mavlink-device-agent/certs/ca.pem",
			CertFile:              "/etc/mavlink-device-agent/certs/client.pem",
			KeyFile:               "/etc/mavlink-device-agent/certs/client.key",
			BinaryFilenamePattern: "mavlink-device-agent-{version}",
			Mode:                  "serial",
			Device:                "/dev/ttyACM0",
			Baud:                  115200,
		},
		GCSConnector: appconnection.GCSConnectorPaths{
			DataDir:               `C:\ProgramData\mavlink-device-gcs-connector`,
			CAFile:                "ca.pem",
			CertFile:              "client.pem",
			KeyFile:               "client.key",
			BinaryFilenamePattern: "mavlink-device-gcs-connector-{version}",
		},
	}
}

type memConnAgentBinaries struct{}

func (memConnAgentBinaries) GetLatestWithBinary(
	context.Context,
	domsoftwarepackage.SoftwareType,
	domsoftwarepackage.OSType,
) (domsoftwarepackage.Package, error) {
	return domsoftwarepackage.Package{}, domain.ErrSoftwarePackageNotFound
}

type memConnectionsRepo struct {
	rows []domconnection.Connection
	list []domconnection.ListItem
}

func (m *memConnectionsRepo) Create(_ context.Context, c domconnection.Connection) error {
	for _, row := range m.rows {
		if row.DMLinkID == c.DMLinkID {
			return domain.ErrConnectionConflict
		}
	}
	m.rows = append(m.rows, c)
	return nil
}

func (m *memConnectionsRepo) Update(_ context.Context, c domconnection.Connection) error {
	for i, row := range m.rows {
		if row.ID == c.ID {
			m.rows[i] = c
			return nil
		}
	}
	return domain.ErrConnectionNotFound
}

func (m *memConnectionsRepo) Get(_ context.Context, id uuid.UUID) (domconnection.Connection, error) {
	for _, row := range m.rows {
		if row.ID == id {
			return row, nil
		}
	}
	return domconnection.Connection{}, domain.ErrConnectionNotFound
}

func (m *memConnectionsRepo) List(_ context.Context, filter domconnection.ListFilter) ([]domconnection.ListItem, int, error) {
	var out []domconnection.ListItem
	if len(m.list) > 0 {
		out = append(out, m.list...)
	} else {
		out = make([]domconnection.ListItem, 0, len(m.rows))
		for _, row := range m.rows {
			out = append(out, domconnection.ListItem{
				ID:              row.ID,
				DroneID:         row.DroneID,
				DMLinkID:        row.DMLinkID,
				GCSControllerID: row.GCSControllerID,
				Status:          row.Status,
				CreatedAt:       row.CreatedAt,
				UpdatedAt:       row.UpdatedAt,
			})
		}
	}
	filtered := make([]domconnection.ListItem, 0, len(out))
	for _, item := range out {
		item = ensureConnectionListPresence(item)
		if filter.DMLinkID != uuid.Nil && item.DMLinkID != filter.DMLinkID {
			continue
		}
		if filter.GCSControllerID != uuid.Nil && item.GCSControllerID != filter.GCSControllerID {
			continue
		}
		if filter.PresenceStatus != "" && item.PresenceStatus != filter.PresenceStatus {
			continue
		}
		filtered = append(filtered, item)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		si, sj := presenceSeverity(filtered[i].PresenceStatus), presenceSeverity(filtered[j].PresenceStatus)
		if si != sj {
			return si < sj
		}
		if !filtered[i].CreatedAt.Equal(filtered[j].CreatedAt) {
			return filtered[i].CreatedAt.Before(filtered[j].CreatedAt)
		}
		return filtered[i].ID.String() < filtered[j].ID.String()
	})
	total := len(filtered)
	if filter.Offset >= total {
		return nil, total, nil
	}
	end := filter.Offset + filter.Limit
	if end > total {
		end = total
	}
	return filtered[filter.Offset:end], total, nil
}

func presenceListItem(
	id string,
	status domconnection.PresenceStatus,
	at time.Time,
	dm, gcs *dompresence.EndpointStatus,
) domconnection.ListItem {
	return domconnection.ListItem{
		ID:                    uuid.MustParse(id),
		DroneID:               connTestDrone,
		DMLinkID:              connTestLink,
		GCSControllerID:       connTestGCS,
		Status:                domconnection.StatusActive,
		PresenceStatus:        status,
		CreatedAt:             at,
		UpdatedAt:             at,
		DMLinkPresence:        dm,
		GCSControllerPresence: gcs,
	}
}

func ensureConnectionListPresence(item domconnection.ListItem) domconnection.ListItem {
	if item.DMLinkPresence == nil {
		item.DMLinkPresence = &dompresence.EndpointStatus{Online: false}
	}
	if item.GCSControllerPresence == nil {
		item.GCSControllerPresence = &dompresence.EndpointStatus{Online: false}
	}
	if item.PresenceStatus == "" {
		item.PresenceStatus = domconnection.DerivePresenceStatus(
			item.DMLinkPresence.Online,
			item.GCSControllerPresence.Online,
		)
	}
	return item
}

func presenceSeverity(status domconnection.PresenceStatus) int {
	switch status {
	case domconnection.PresenceStatusOnline:
		return 0
	case domconnection.PresenceStatusPartial:
		return 1
	default:
		return 2
	}
}

func (m *memConnectionsRepo) ListAll(context.Context) ([]domconnection.Connection, error) {
	return append([]domconnection.Connection(nil), m.rows...), nil
}

type connRefStore struct {
	drones       map[uuid.UUID]domdrone.Drone
	links        map[uuid.UUID]domdmlink.Link
	gcs          map[uuid.UUID]domgcscontroller.Controller
	linkMaterial map[uuid.UUID]connSealed
	gcsMaterial  map[uuid.UUID]connSealed
}

type connSealed struct {
	enc   []byte
	keyID string
}

type connPackageRefs struct {
	*connRefStore
	settings domsettings.Settings
}

func newConnRefStore() *connRefStore {
	return &connRefStore{
		drones: map[uuid.UUID]domdrone.Drone{
			connTestDrone: {ID: connTestDrone, DisplayName: "alpha-1", Status: domdrone.StatusActive},
		},
		links: map[uuid.UUID]domdmlink.Link{
			connTestLink: {
				ID: connTestLink, DisplayName: "link-1", IdentifierID: 1000, Status: domdmlink.StatusActive,
			},
		},
		gcs: map[uuid.UUID]domgcscontroller.Controller{
			connTestGCS: {
				ID: connTestGCS, DisplayName: "ctrl-1", IdentifierID: 1001,
				IP: "127.0.0.1", Port: 5760, Status: domgcscontroller.StatusActive,
			},
		},
		linkMaterial: map[uuid.UUID]connSealed{},
		gcsMaterial:  map[uuid.UUID]connSealed{},
	}
}

func newConnPackageRefStore(t *testing.T) *connPackageRefs {
	t.Helper()
	cipher := mustSettingsCipher(t)
	issued, err := appcert.NewIssuer().IssueCA()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	refs := newConnRefStore()
	refs.linkMaterial[connTestLink] = mustSealConnMaterial(t, cipher, appcrypto.DMLinkMaterialAAD, "dm-cert", "dm-key")
	refs.gcsMaterial[connTestGCS] = mustSealConnMaterial(t, cipher, appcrypto.GCSControllerMaterialAAD, "gcs-cert", "gcs-key")
	return &connPackageRefs{
		connRefStore: refs,
		settings: domsettings.Settings{
			CA: domsettings.CAConfig{
				Certificate: issued.Certificate,
				PrivateKey:  issued.PrivateKey,
				Fingerprint: issued.Fingerprint,
				NotBefore:   issued.NotBefore,
				NotAfter:    issued.NotAfter,
			},
			RouterAddress: "mavlink.router.local",
			RouterPort:    "8086",
			CreatedAt:     now,
			UpdatedAt:     now,
		},
	}
}

func mustSealConnMaterial(t *testing.T, cipher *appcrypto.SettingsCipher, aad []byte, cert, key string) connSealed {
	t.Helper()
	plain, err := json.Marshal(map[string]string{"certificate": cert, "private_key": key})
	if err != nil {
		t.Fatal(err)
	}
	enc, err := cipher.Encrypt(plain, aad)
	if err != nil {
		t.Fatal(err)
	}
	return connSealed{enc: enc, keyID: cipher.KeyID()}
}

type memConnDrones struct{ *connRefStore }

func (m memConnDrones) Create(context.Context, domdrone.Drone) error { return nil }
func (m memConnDrones) Update(context.Context, domdrone.Drone) error {
	return domain.ErrDroneNotFound
}
func (m memConnDrones) Get(_ context.Context, id uuid.UUID) (domdrone.Drone, error) {
	got, ok := m.drones[id]
	if !ok || got.DeletedAt != nil {
		return domdrone.Drone{}, domain.ErrDroneNotFound
	}
	return got, nil
}
func (m memConnDrones) List(context.Context, domdrone.ListFilter) ([]domdrone.Drone, int, error) {
	return nil, 0, nil
}

type memConnDMLinks struct{ *connRefStore }

func (m memConnDMLinks) Create(context.Context, domdmlink.Link, []byte, string) error { return nil }
func (m memConnDMLinks) Update(context.Context, domdmlink.Link) error {
	return domain.ErrDMLinkNotFound
}
func (m memConnDMLinks) Get(_ context.Context, id uuid.UUID) (domdmlink.Link, error) {
	got, ok := m.links[id]
	if !ok || got.DeletedAt != nil {
		return domdmlink.Link{}, domain.ErrDMLinkNotFound
	}
	return got, nil
}
func (m memConnDMLinks) GetMaterial(_ context.Context, id uuid.UUID) (domdmlink.Link, []byte, string, error) {
	got, ok := m.links[id]
	if !ok || got.DeletedAt != nil {
		return domdmlink.Link{}, nil, "", domain.ErrDMLinkNotFound
	}
	mat, ok := m.linkMaterial[id]
	if !ok {
		return domdmlink.Link{}, nil, "", domain.ErrDMLinkNotFound
	}
	return got, append([]byte(nil), mat.enc...), mat.keyID, nil
}
func (m memConnDMLinks) List(context.Context, domdmlink.ListFilter) ([]domdmlink.Link, int, error) {
	return nil, 0, nil
}
func (m memConnDMLinks) ListAll(context.Context) ([]domdmlink.Link, error) {
	return nil, nil
}

type memConnGCSControllers struct{ *connRefStore }

func (m memConnGCSControllers) Create(context.Context, domgcscontroller.Controller, []byte, string) error {
	return nil
}
func (m memConnGCSControllers) Update(context.Context, domgcscontroller.Controller) error {
	return domain.ErrGCSControllerNotFound
}
func (m memConnGCSControllers) Get(_ context.Context, id uuid.UUID) (domgcscontroller.Controller, error) {
	got, ok := m.gcs[id]
	if !ok || got.DeletedAt != nil {
		return domgcscontroller.Controller{}, domain.ErrGCSControllerNotFound
	}
	return got, nil
}
func (m memConnGCSControllers) GetMaterial(_ context.Context, id uuid.UUID) (domgcscontroller.Controller, []byte, string, error) {
	got, ok := m.gcs[id]
	if !ok || got.DeletedAt != nil {
		return domgcscontroller.Controller{}, nil, "", domain.ErrGCSControllerNotFound
	}
	mat, ok := m.gcsMaterial[id]
	if !ok {
		return domgcscontroller.Controller{}, nil, "", domain.ErrGCSControllerNotFound
	}
	return got, append([]byte(nil), mat.enc...), mat.keyID, nil
}
func (m memConnGCSControllers) List(context.Context, domgcscontroller.ListFilter) ([]domgcscontroller.Controller, int, error) {
	return nil, 0, nil
}
func (m memConnGCSControllers) ListAll(context.Context) ([]domgcscontroller.Controller, error) {
	return nil, nil
}

type memConnPackages struct {
	rows []domconnection.Package
}

func (m *memConnPackages) Create(_ context.Context, pkg domconnection.Package) error {
	m.rows = append(m.rows, pkg)
	return nil
}

func (m *memConnPackages) GetWithBinary(_ context.Context, id uuid.UUID) (domconnection.Package, error) {
	for _, row := range m.rows {
		if row.ID == id {
			out := row
			out.BinaryData = append([]byte(nil), row.BinaryData...)
			return out, nil
		}
	}
	return domconnection.Package{}, domain.ErrConnectionPackageNotFound
}

func (m *memConnPackages) MarkUsed(_ context.Context, pkg domconnection.Package) error {
	for i, row := range m.rows {
		if row.ID == pkg.ID {
			if row.Used {
				return domain.ErrConnectionPackageNotFound
			}
			m.rows[i] = pkg
			return nil
		}
	}
	return domain.ErrConnectionPackageNotFound
}

type memConnDownloadTokens struct {
	rows []struct {
		token     uuid.UUID
		packageID uuid.UUID
	}
}

func (m *memConnDownloadTokens) Save(_ context.Context, token, packageID uuid.UUID, _ time.Duration) error {
	m.rows = append(m.rows, struct {
		token     uuid.UUID
		packageID uuid.UUID
	}{token: token, packageID: packageID})
	return nil
}

func (m *memConnDownloadTokens) Get(_ context.Context, token uuid.UUID) (uuid.UUID, bool, error) {
	for _, row := range m.rows {
		if row.token == token {
			return row.packageID, true, nil
		}
	}
	return uuid.Nil, false, nil
}

type memConnCASource struct {
	settings domsettings.Settings
}

func (m *memConnCASource) GetMaterial(context.Context) (domsettings.Settings, error) {
	return m.settings, nil
}
