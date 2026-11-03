package router

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mavlink-device-management-service/internal/application/auth"
	appcert "mavlink-device-management-service/internal/application/cert"
	appconnection "mavlink-device-management-service/internal/application/connection"
	appdmlink "mavlink-device-management-service/internal/application/dmlink"
	appdrone "mavlink-device-management-service/internal/application/drone"
	appdronetype "mavlink-device-management-service/internal/application/dronetype"
	appgcscontroller "mavlink-device-management-service/internal/application/gcscontroller"
	appidentity "mavlink-device-management-service/internal/application/identity"
	appsoftwarepackage "mavlink-device-management-service/internal/application/softwarepackage"
	appsystemsettings "mavlink-device-management-service/internal/application/systemsettings"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/domain"
	domconnection "mavlink-device-management-service/internal/domain/connection"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
	domdrone "mavlink-device-management-service/internal/domain/drone"
	"mavlink-device-management-service/internal/domain/dronetype"
	domgcscontroller "mavlink-device-management-service/internal/domain/gcscontroller"
	"mavlink-device-management-service/internal/domain/grant"
	"mavlink-device-management-service/internal/domain/identity"
	"mavlink-device-management-service/internal/domain/identitycertificate"
	pkg "mavlink-device-management-service/internal/domain/softwarepackage"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	"mavlink-device-management-service/internal/domain/user"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
	"mavlink-device-management-service/internal/presentation/http/handler"
	"mavlink-device-management-service/internal/presentation/http/response"
)

const (
	validFP                   = "311167ae99fb06e79c06ebd255811de17a698bad60993e2dacbfe1cfb7ac5b40"
	routerIdentitySettingsKey = "NS9ovLXNR9SdM9eG8X0ypnX9Bf/Fl/HCVNekn4RgoBw="
)

func TestHealth_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/health", nil, "")
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d", w.Code)
	}
}

func TestIdentities_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/identities", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestIdentities_AdminAllowed(t *testing.T) {
	body := `{"role":"DEVICE","display_name":"device-a"}`
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/identities", strings.NewReader(body), "ok")
	if w.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestIdentitiesFingerprint_NoCookie(t *testing.T) {
	id := uuid.MustParse("0193b000-0000-7000-8000-000000000001")
	body := strings.NewReader(`{"fingerprint":"` + validFP + `"}`)
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/identities/"+id.String()+"/fingerprint", body, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestIdentitiesDelete_NoCookie(t *testing.T) {
	id := uuid.MustParse("0193b000-0000-7000-8000-000000000001")
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodDelete, "/api/management/v1/identities/"+id.String(), nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestIdentities_ForbiddenRole(t *testing.T) {
	w := serve(t, testEngine(t, user.Role("OPERATOR")), http.MethodGet, "/api/management/v1/identities", nil, "ok")
	if w.Code != http.StatusForbidden || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestChangePassword_NoCookie(t *testing.T) {
	body := strings.NewReader(`{"old_password":"a","new_password":"b"}`)
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/auth/change-password", body, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestSetPassword_NoCookie(t *testing.T) {
	body := strings.NewReader(`{"new_password":"newer-pass"}`)
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/users/"+user.SuperadminID.String()+"/password", body, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDeactivateUser_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/users/"+user.SuperadminID.String()+"/deactivate", strings.NewReader(`{}`), "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestActivateUser_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/users/"+user.SuperadminID.String()+"/activate", strings.NewReader(`{}`), "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestCreateUser_NoCookie(t *testing.T) {
	body := strings.NewReader(`{"username":"ada","password":"secret-pass","fullname":"Ada Lovelace","role":"ADMIN"}`)
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/users", body, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestSoftwarePackages_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/software-packages", strings.NewReader(""), "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestSoftwarePackagesList_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/software-packages", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestSoftwarePackagesDelete_NoCookie(t *testing.T) {
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000ff")
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodDelete, "/api/management/v1/software-packages/"+id.String(), nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestSoftwarePackagesDeactivate_NoCookie(t *testing.T) {
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000ff")
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/software-packages/"+id.String()+"/deactivate", strings.NewReader(`{}`), "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestSoftwarePackagesActivate_NoCookie(t *testing.T) {
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000ff")
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/software-packages/"+id.String()+"/activate", strings.NewReader(`{}`), "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestSoftwarePackagesDownload_NoCookie(t *testing.T) {
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000ff")
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/software-packages/"+id.String()+"/download", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestSoftwarePackagesGet_NoCookie(t *testing.T) {
	id := uuid.MustParse("01900000-0000-7000-8000-0000000000ff")
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/software-packages/"+id.String(), nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestListUsers_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/users", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestSystemSettings_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/system-settings", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestSystemSettingsMaterial_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/system-settings/material", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDroneTypes_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/drone-types", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDrones_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/drones", strings.NewReader(`{"display_name":"alpha-1","type":"VTOL"}`), "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDronesList_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/drones", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDronesGet_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/drones/01900000-0000-7000-8000-0000000000ff", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDronesActivate_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/drones/01900000-0000-7000-8000-0000000000ff/activate", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDronesDeactivate_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/drones/01900000-0000-7000-8000-0000000000ff/deactivate", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDronesDelete_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodDelete, "/api/management/v1/drones/01900000-0000-7000-8000-0000000000ff", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDronesUpdate_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPut, "/api/management/v1/drones/01900000-0000-7000-8000-0000000000ff", strings.NewReader(`{"display_name":"beta-2","type":"VTOL"}`), "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDMLinks_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/dm-links", strings.NewReader(`{"display_name":"link-1"}`), "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDMLinksList_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/dm-links", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDMLinksGet_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/dm-links/01900000-0000-7000-8000-0000000000ff", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDMLinksUpdate_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPut, "/api/management/v1/dm-links/01900000-0000-7000-8000-0000000000ff", strings.NewReader(`{"display_name":"link-2"}`), "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDMLinksActivate_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/dm-links/01900000-0000-7000-8000-0000000000ff/activate", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDMLinksDeactivate_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/dm-links/01900000-0000-7000-8000-0000000000ff/deactivate", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDMLinksDelete_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodDelete, "/api/management/v1/dm-links/01900000-0000-7000-8000-0000000000ff", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestDMLinksGetMaterial_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/dm-links/01900000-0000-7000-8000-0000000000ff/material", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestGCSControllers_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/gcs-controllers", strings.NewReader(`{"display_name":"ctrl-1"}`), "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestGCSControllersList_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/gcs-controllers", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestGCSControllersGet_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/gcs-controllers/01900000-0000-7000-8000-0000000000ff", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestGCSControllersUpdate_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPut, "/api/management/v1/gcs-controllers/01900000-0000-7000-8000-0000000000ff", strings.NewReader(`{"display_name":"ctrl-2"}`), "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestGCSControllersActivate_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/gcs-controllers/01900000-0000-7000-8000-0000000000ff/activate", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestGCSControllersDeactivate_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/gcs-controllers/01900000-0000-7000-8000-0000000000ff/deactivate", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestGCSControllersDelete_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodDelete, "/api/management/v1/gcs-controllers/01900000-0000-7000-8000-0000000000ff", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestGCSControllersGetMaterial_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/gcs-controllers/01900000-0000-7000-8000-0000000000ff/material", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestConnections_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/connections", strings.NewReader(`{"drone_id":"01900000-0000-7000-8000-0000000000b1","dm_link_id":"01900000-0000-7000-8000-0000000000b2","gcs_controller_id":"01900000-0000-7000-8000-0000000000b3"}`), "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestConnectionsList_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/connections", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestConnectionsGet_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/connections/01900000-0000-7000-8000-0000000000ff", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestConnectionsCreatePackage_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/connections/01900000-0000-7000-8000-0000000000ff/packages", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestConnectionPackagesDownload_NoCookie_NotFound(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodGet, "/api/management/v1/connection-packages/01900000-0000-7000-8000-0000000000ff", nil, "")
	if w.Code != http.StatusNotFound || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestConnectionsActivate_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/connections/01900000-0000-7000-8000-0000000000ff/activate", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestConnectionsDeactivate_NoCookie(t *testing.T) {
	w := serve(t, testEngine(t, user.RoleAdmin), http.MethodPost, "/api/management/v1/connections/01900000-0000-7000-8000-0000000000ff/deactivate", nil, "")
	if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func testEngine(t *testing.T, role user.Role) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	actor := uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	caSource := mustRouterCASource(t)
	clientIssuer := appcert.NewIssuer()
	cipher := mustRouterCipher(t)
	counters := memRouterIdentifierCounters{}
	listCfg := config.ListConfig{DefaultLimit: 20, DefaultPage: 1, MaxLimit: 100}
	repo := &memIdentities{byID: map[uuid.UUID]identity.Identity{}}
	identities := handler.NewIdentities(appidentity.NewService(
		repo,
		memGrants{},
		memRouterIdentityCerts{},
		caSource,
		clientIssuer,
		cipher,
		memTx{},
	), response.New(), listCfg)
	pkgSvc, err := appsoftwarepackage.NewService(&memPackages{}, memTx{}, appsoftwarepackage.Policy{MaxUploadBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	return New(Handlers{
		Health:           handler.NewHealth(nil, response.New()),
		Identities:       identities,
		Auth:             handler.NewAuth(nil, nil, nil, nil, response.New(), config.AuthCookieConfig{AccessName: "management_access", RefreshName: "management_refresh"}),
		Users:            handler.NewUsers(nil, nil, nil, nil, response.New(), listCfg),
		SoftwarePackages: handler.NewSoftwarePackages(pkgSvc, response.New(), listCfg),
		SystemSettings:   handler.NewSystemSettings(appsystemsettings.NewService(memSystemSettings{}, stubSettingsCipher{}), response.New()),
		DroneTypes:       handler.NewDroneTypes(appdronetype.NewService(memRouterDroneTypes{}), response.New()),
		Drones:           handler.NewDrones(appdrone.NewService(memRouterDrones{}, memRouterDroneTypes{}), response.New(), listCfg),
		DMLinks: handler.NewDMLinks(appdmlink.NewService(
			memRouterDMLinks{},
			counters,
			caSource,
			clientIssuer,
			cipher,
			memTx{},
		), response.New(), listCfg),
		GCSControllers: handler.NewGCSControllers(appgcscontroller.NewService(
			memRouterGCSControllers{},
			counters,
			caSource,
			clientIssuer,
			cipher,
			memTx{},
		), response.New(), listCfg),
		Connections: handler.NewConnections(appconnection.NewService(
			memRouterConnections{},
			memRouterConnectionPackages{},
			memRouterDrones{},
			memRouterDMLinks{},
			memRouterGCSControllers{},
			caSource,
			cipher,
			memRouterConnectionPackageTokens{},
			appconnection.Policy{
				DownloadURLBase:  "http://localhost:8080/api/management/v1/connection-packages",
				DownloadTokenTTL: time.Hour,
			},
		), response.New(), listCfg),
	}, gin.TestMode, Access{
		Codec: &stubCodec{claims: auth.TokenClaims{
			Use:       auth.TokenUseAccess,
			Subject:   actor,
			Role:      role,
			SessionID: uuid.MustParse("01900000-0000-7000-8000-0000000000bb"),
		}},
		CookieName: "management_access",
	})
}

func serve(t *testing.T, r *gin.Engine, method, path string, body *strings.Reader, access string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body != nil {
		req = httptest.NewRequest(method, path, body)
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	if access != "" {
		req.AddCookie(&http.Cookie{Name: "management_access", Value: access})
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

type stubCodec struct {
	claims auth.TokenClaims
}

func (s *stubCodec) Sign(auth.TokenClaims) (string, error) { return "token", nil }
func (s *stubCodec) ParseRefresh(string, time.Time) (auth.TokenClaims, error) {
	return auth.TokenClaims{}, errors.New("unused")
}
func (s *stubCodec) ParseAccess(compact string, _ time.Time) (auth.TokenClaims, error) {
	if compact == "" {
		return auth.TokenClaims{}, errors.New("empty")
	}
	return s.claims, nil
}

type memIdentities struct {
	byID map[uuid.UUID]identity.Identity
}

func (m *memIdentities) Create(_ context.Context, id identity.Identity) error {
	m.byID[id.ID] = id
	return nil
}
func (m *memIdentities) Update(_ context.Context, id identity.Identity) error {
	m.byID[id.ID] = id
	return nil
}
func (m *memIdentities) Get(_ context.Context, id uuid.UUID) (identity.Identity, error) {
	return m.byID[id], nil
}
func (m *memIdentities) Delete(_ context.Context, id uuid.UUID) error {
	delete(m.byID, id)
	return nil
}
func (m *memIdentities) List(context.Context, identity.ListFilter) ([]identity.Identity, error) {
	return nil, nil
}
func (m *memIdentities) ListAll(context.Context) ([]identity.Identity, error) { return nil, nil }

type memGrants struct{}

func (memGrants) Create(context.Context, grant.Grant) error { return nil }
func (memGrants) Update(context.Context, grant.Grant) error { return nil }
func (memGrants) Get(context.Context, uuid.UUID) (grant.Grant, error) {
	return grant.Grant{}, domain.ErrGrantNotFound
}
func (memGrants) List(context.Context, grant.ListFilter) ([]grant.Grant, error) {
	return nil, nil
}
func (memGrants) ListAll(context.Context) ([]grant.Grant, error)            { return nil, nil }
func (memGrants) ExistsByIdentity(context.Context, uuid.UUID) (bool, error) { return false, nil }

type memSystemSettings struct{}

func (memSystemSettings) Get(context.Context) (domsettings.Record, error) {
	return domsettings.Record{RouterAddress: "mavlink.router.local", EncKeyID: "v1"}, nil
}

type stubSettingsCipher struct{}

func (stubSettingsCipher) Decrypt([]byte, string, []byte) ([]byte, error) {
	return nil, domain.ErrSystemSettingsUnavailable
}

type memTx struct{}

func (memTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (memTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type memPackages struct{}

func (memPackages) Create(context.Context, pkg.Package) error {
	return domain.ErrSoftwarePackageConflict
}

func (memPackages) Get(context.Context, uuid.UUID) (pkg.Package, error) {
	return pkg.Package{}, domain.ErrSoftwarePackageNotFound
}

func (memPackages) GetWithBinary(context.Context, uuid.UUID) (pkg.Package, error) {
	return pkg.Package{}, domain.ErrSoftwarePackageNotFound
}

func (memPackages) Update(context.Context, pkg.Package) error {
	return domain.ErrSoftwarePackageNotFound
}

func (memPackages) ClearLatest(context.Context, pkg.SoftwareType, pkg.OSType) error {
	return nil
}

func (memPackages) List(context.Context, pkg.ListFilter) ([]pkg.Package, error) {
	return nil, nil
}

func (memPackages) Delete(context.Context, uuid.UUID) error {
	return domain.ErrSoftwarePackageNotFound
}

func mustRouterCipher(t *testing.T) *appcrypto.SettingsCipher {
	t.Helper()
	cipher, err := appcrypto.NewSettingsCipher(routerIdentitySettingsKey, "v1")
	if err != nil {
		t.Fatal(err)
	}
	return cipher
}

func mustRouterCASource(t *testing.T) *memRouterCASource {
	t.Helper()
	issued, err := appcert.NewIssuer().IssueCA()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	return &memRouterCASource{settings: domsettings.Settings{
		CA: domsettings.CAConfig{
			Certificate: issued.Certificate,
			PrivateKey:  issued.PrivateKey,
			Fingerprint: issued.Fingerprint,
			NotBefore:   issued.NotBefore,
			NotAfter:    issued.NotAfter,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}}
}

type memRouterCASource struct {
	settings domsettings.Settings
}

func (m *memRouterCASource) GetMaterial(context.Context) (domsettings.Settings, error) {
	return m.settings, nil
}

type memRouterIdentityCerts struct{}

func (memRouterIdentityCerts) Create(context.Context, identitycertificate.Certificate, []byte, string) error {
	return nil
}

type memRouterDroneTypes struct{}

func (memRouterDroneTypes) List(context.Context) ([]dronetype.DroneType, error) {
	return nil, nil
}

func (memRouterDroneTypes) Exists(context.Context, string) (bool, error) {
	return true, nil
}

type memRouterDrones struct{}

func (memRouterDrones) Create(context.Context, domdrone.Drone) error {
	return nil
}

func (memRouterDrones) Update(context.Context, domdrone.Drone) error {
	return domain.ErrDroneNotFound
}

func (memRouterDrones) Get(context.Context, uuid.UUID) (domdrone.Drone, error) {
	return domdrone.Drone{}, domain.ErrDroneNotFound
}

func (memRouterDrones) List(context.Context, domdrone.ListFilter) ([]domdrone.Drone, error) {
	return nil, nil
}

type memRouterDMLinks struct{}

func (memRouterDMLinks) Create(context.Context, domdmlink.Link, []byte, string) error {
	return nil
}

func (memRouterDMLinks) Update(context.Context, domdmlink.Link) error {
	return domain.ErrDMLinkNotFound
}

func (memRouterDMLinks) Get(context.Context, uuid.UUID) (domdmlink.Link, error) {
	return domdmlink.Link{}, domain.ErrDMLinkNotFound
}

func (memRouterDMLinks) GetMaterial(context.Context, uuid.UUID) (domdmlink.Link, []byte, string, error) {
	return domdmlink.Link{}, nil, "", domain.ErrDMLinkNotFound
}

func (memRouterDMLinks) List(context.Context, domdmlink.ListFilter) ([]domdmlink.Link, error) {
	return nil, nil
}

func (memRouterDMLinks) ListAll(context.Context) ([]domdmlink.Link, error) {
	return nil, nil
}

type memRouterGCSControllers struct{}

func (memRouterGCSControllers) Create(context.Context, domgcscontroller.Controller, []byte, string) error {
	return nil
}

func (memRouterGCSControllers) Update(context.Context, domgcscontroller.Controller) error {
	return domain.ErrGCSControllerNotFound
}

func (memRouterGCSControllers) Get(context.Context, uuid.UUID) (domgcscontroller.Controller, error) {
	return domgcscontroller.Controller{}, domain.ErrGCSControllerNotFound
}

func (memRouterGCSControllers) GetMaterial(context.Context, uuid.UUID) (domgcscontroller.Controller, []byte, string, error) {
	return domgcscontroller.Controller{}, nil, "", domain.ErrGCSControllerNotFound
}

func (memRouterGCSControllers) List(context.Context, domgcscontroller.ListFilter) ([]domgcscontroller.Controller, error) {
	return nil, nil
}

func (memRouterGCSControllers) ListAll(context.Context) ([]domgcscontroller.Controller, error) {
	return nil, nil
}

type memRouterConnections struct{}

func (memRouterConnections) Create(context.Context, domconnection.Connection) error {
	return nil
}

func (memRouterConnections) Update(context.Context, domconnection.Connection) error {
	return domain.ErrConnectionNotFound
}

func (memRouterConnections) Get(context.Context, uuid.UUID) (domconnection.Connection, error) {
	return domconnection.Connection{}, domain.ErrConnectionNotFound
}

func (memRouterConnections) List(context.Context, domconnection.ListFilter) ([]domconnection.ListItem, error) {
	return nil, nil
}

func (memRouterConnections) ListAll(context.Context) ([]domconnection.Connection, error) {
	return nil, nil
}

type memRouterConnectionPackages struct{}

func (memRouterConnectionPackages) Create(context.Context, domconnection.Package) error {
	return nil
}

func (memRouterConnectionPackages) GetWithBinary(context.Context, uuid.UUID) (domconnection.Package, error) {
	return domconnection.Package{}, domain.ErrConnectionPackageNotFound
}

func (memRouterConnectionPackages) MarkUsed(context.Context, domconnection.Package) error {
	return domain.ErrConnectionPackageNotFound
}

type memRouterConnectionPackageTokens struct{}

func (memRouterConnectionPackageTokens) Save(context.Context, uuid.UUID, uuid.UUID, time.Duration) error {
	return nil
}

func (memRouterConnectionPackageTokens) Get(context.Context, uuid.UUID) (uuid.UUID, bool, error) {
	return uuid.Nil, false, nil
}

type memRouterIdentifierCounters struct{}

func (memRouterIdentifierCounters) Next(context.Context, string) (int64, error) {
	return domdmlink.MinIdentifierID, nil
}
