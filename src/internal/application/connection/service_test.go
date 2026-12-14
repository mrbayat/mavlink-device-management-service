package connection_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	appcert "mavlink-device-management-service/internal/application/cert"
	appconnection "mavlink-device-management-service/internal/application/connection"
	"mavlink-device-management-service/internal/domain"
	domconnection "mavlink-device-management-service/internal/domain/connection"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
	domdrone "mavlink-device-management-service/internal/domain/drone"
	domgcscontroller "mavlink-device-management-service/internal/domain/gcscontroller"
	dompolicy "mavlink-device-management-service/internal/domain/policy"
	domsoftwarepackage "mavlink-device-management-service/internal/domain/softwarepackage"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
)

const testSettingsKey = "NS9ovLXNR9SdM9eG8X0ypnX9Bf/Fl/HCVNekn4RgoBw="

var (
	testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")
	testDrone = uuid.MustParse("01900000-0000-7000-8000-0000000000b1")
	testLink  = uuid.MustParse("01900000-0000-7000-8000-0000000000b2")
	testGCS   = uuid.MustParse("01900000-0000-7000-8000-0000000000b3")
)

func TestCreate_PersistsActiveConnection(t *testing.T) {
	t.Parallel()
	repo := &memConnections{}
	svc := newService(repo, activeRefs())
	got, err := svc.Create(context.Background(), testActor, " note ", testDrone.String(), testLink.String(), testGCS.String(), false)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID == uuid.Nil || got.Status != domconnection.StatusActive {
		t.Fatalf("got=%+v", got)
	}
	if got.Description != "note" || got.DroneID != testDrone || got.DMLinkID != testLink || got.GCSControllerID != testGCS {
		t.Fatalf("got=%+v", got)
	}
	if len(repo.rows) != 1 || repo.rows[0].ID != got.ID {
		t.Fatalf("stored=%+v", repo.rows)
	}
}

func TestCreate_RejectsDuplicateDMLink(t *testing.T) {
	t.Parallel()
	repo := &memConnections{}
	svc := newService(repo, activeRefs())
	if _, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String(), false); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String(), false)
	if err != domain.ErrConnectionConflict {
		t.Fatalf("got %v", err)
	}
}

func TestCreate_PublishPolicy(t *testing.T) {
	t.Parallel()
	publishErr := errors.New("publish failed")
	cases := []struct {
		name      string
		publish   bool
		pubErr    error
		wantCalls int
		wantErr   error
	}{
		{name: "false_skips", publish: false, wantCalls: 0},
		{name: "true_publishes", publish: true, wantCalls: 1},
		{name: "true_propagates_error", publish: true, pubErr: publishErr, wantCalls: 1, wantErr: publishErr},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			pub := &stubPolicyPublisher{err: tc.pubErr}
			svc := newService(&memConnections{}, activeRefs())
			svc.SetPolicyPublisher(pub)
			_, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String(), tc.publish)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("got %v", err)
				}
			} else if err != nil {
				t.Fatal(err)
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

func TestCreate_RejectsMissingInactiveOrDeletedRefs(t *testing.T) {
	t.Parallel()
	missingDrone := uuid.MustParse("01900000-0000-7000-8000-0000000000ff").String()
	missingLink := uuid.MustParse("01900000-0000-7000-8000-0000000000fe").String()
	missingGCS := uuid.MustParse("01900000-0000-7000-8000-0000000000fd").String()
	cases := []struct {
		name  string
		refs  *refStore
		drone string
		link  string
		gcs   string
		want  error
	}{
		{"drone_missing", activeRefs(), missingDrone, testLink.String(), testGCS.String(), domain.ErrDroneNotFound},
		{"link_missing", activeRefs(), testDrone.String(), missingLink, testGCS.String(), domain.ErrDMLinkNotFound},
		{"gcs_missing", activeRefs(), testDrone.String(), testLink.String(), missingGCS, domain.ErrGCSControllerNotFound},
		{"drone_inactive", withInactiveDrone(), testDrone.String(), testLink.String(), testGCS.String(), domain.ErrInvalidConnection},
		{"link_inactive", withInactiveLink(), testDrone.String(), testLink.String(), testGCS.String(), domain.ErrInvalidConnection},
		{"gcs_inactive", withInactiveGCS(), testDrone.String(), testLink.String(), testGCS.String(), domain.ErrInvalidConnection},
		{"drone_deleted", withDeletedDrone(), testDrone.String(), testLink.String(), testGCS.String(), domain.ErrDroneNotFound},
		{"link_deleted", withDeletedLink(), testDrone.String(), testLink.String(), testGCS.String(), domain.ErrDMLinkNotFound},
		{"gcs_deleted", withDeletedGCS(), testDrone.String(), testLink.String(), testGCS.String(), domain.ErrGCSControllerNotFound},
		{"bad_uuid", activeRefs(), "not-a-uuid", testLink.String(), testGCS.String(), domain.ErrInvalidConnection},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			svc := newService(&memConnections{}, tc.refs)
			_, err := svc.Create(context.Background(), testActor, "", tc.drone, tc.link, tc.gcs, false)
			if err != tc.want {
				t.Fatalf("got %v want %v", err, tc.want)
			}
		})
	}
}

func TestGet_ReturnsConnection(t *testing.T) {
	t.Parallel()
	svc := newService(&memConnections{}, activeRefs())
	created, err := svc.Create(context.Background(), testActor, "note", testDrone.String(), testLink.String(), testGCS.String(), false)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != created.ID || got.Description != "note" || got.Status != domconnection.StatusActive {
		t.Fatalf("got=%+v", got)
	}
	if got.DroneID != testDrone || got.DMLinkID != testLink || got.GCSControllerID != testGCS {
		t.Fatalf("refs=%+v", got)
	}
}

func TestGet_NotFound(t *testing.T) {
	t.Parallel()
	svc := newService(&memConnections{}, activeRefs())
	_, err := svc.Get(context.Background(), uuid.MustParse("01900000-0000-7000-8000-0000000000ff"))
	if err != domain.ErrConnectionNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestList_PagesItems(t *testing.T) {
	t.Parallel()
	repo := &memConnections{}
	svc := newService(repo, activeRefs())
	first, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String(), false)
	if err != nil {
		t.Fatal(err)
	}
	secondLink := uuid.MustParse("01900000-0000-7000-8000-0000000000c2")
	refs := activeRefs()
	refs.links[secondLink] = domdmlink.Link{ID: secondLink, Status: domdmlink.StatusActive}
	svc2 := newService(repo, refs)
	second, err := svc2.Create(context.Background(), testActor, "", testDrone.String(), secondLink.String(), testGCS.String(), false)
	if err != nil {
		t.Fatal(err)
	}
	page1, _, err := svc.List(context.Background(), appconnection.ListInput{Limit: 1, Page: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(page1) != 1 || page1[0].ID != first.ID {
		t.Fatalf("page1=%+v", page1)
	}
	page2, _, err := svc.List(context.Background(), appconnection.ListInput{Limit: 1, Page: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(page2) != 1 || page2[0].ID != second.ID {
		t.Fatalf("page2=%+v", page2)
	}
}

func TestList_ForwardsPresenceStatusFilter(t *testing.T) {
	t.Parallel()
	repo := &memConnections{}
	svc := newService(repo, activeRefs())
	_, _, err := svc.List(context.Background(), appconnection.ListInput{
		Limit: 10, Page: 1, PresenceStatus: domconnection.PresenceStatusPartial,
	})
	if err != nil {
		t.Fatal(err)
	}
	if repo.last.PresenceStatus != domconnection.PresenceStatusPartial {
		t.Fatalf("last filter=%+v", repo.last)
	}
}

func TestList_ForwardsEndpointIDFilters(t *testing.T) {
	t.Parallel()
	repo := &memConnections{}
	svc := newService(repo, activeRefs())
	_, _, err := svc.List(context.Background(), appconnection.ListInput{
		Limit: 10, Page: 1, DMLinkID: testLink, GCSControllerID: testGCS,
	})
	if err != nil {
		t.Fatal(err)
	}
	if repo.last.DMLinkID != testLink || repo.last.GCSControllerID != testGCS {
		t.Fatalf("last filter=%+v", repo.last)
	}
}

func TestDeactivateActivate_TogglesStatus(t *testing.T) {
	t.Parallel()
	repo := &memConnections{}
	svc := newService(repo, activeRefs())
	created, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String(), false)
	if err != nil {
		t.Fatal(err)
	}
	inactive, err := svc.Deactivate(context.Background(), testActor, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if inactive.Status != domconnection.StatusInactive || inactive.DeactivatedAt == nil || inactive.DeactivatedBy == nil {
		t.Fatalf("inactive=%+v", inactive)
	}
	if _, err := svc.Deactivate(context.Background(), testActor, created.ID); err != domain.ErrConnectionAlreadyInactive {
		t.Fatalf("second deactivate: %v", err)
	}
	active, err := svc.Activate(context.Background(), testActor, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if active.Status != domconnection.StatusActive || active.DeactivatedAt != nil || active.DeactivatedBy != nil {
		t.Fatalf("active=%+v", active)
	}
	if _, err := svc.Activate(context.Background(), testActor, created.ID); err != domain.ErrConnectionAlreadyActive {
		t.Fatalf("second activate: %v", err)
	}
}

func TestDeactivate_NotFound(t *testing.T) {
	t.Parallel()
	svc := newService(&memConnections{}, activeRefs())
	_, err := svc.Deactivate(context.Background(), testActor, uuid.MustParse("01900000-0000-7000-8000-0000000000ff"))
	if err != domain.ErrConnectionNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestCreatePackage_StoresUnusedZip(t *testing.T) {
	t.Parallel()
	connRepo := &memConnections{}
	pkgRepo := &memPackages{}
	tokens := &memDownloadTokens{}
	refs := packageRefs(t)
	svc := newPackageService(t, connRepo, pkgRepo, tokens, refs)
	created, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String(), false)
	if err != nil {
		t.Fatal(err)
	}
	url, err := svc.CreatePackage(context.Background(), testActor, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgRepo.rows) != 1 || len(pkgRepo.rows[0].BinaryData) == 0 {
		t.Fatalf("stored=%+v", pkgRepo.rows)
	}
	pkg := pkgRepo.rows[0]
	if pkg.Used || pkg.UsedAt != nil || pkg.ConnectionID != created.ID {
		t.Fatalf("pkg=%+v", pkg)
	}
	if pkg.Name != "alpha-1 link-1(1000) ctrl-1(1001).zip" {
		t.Fatalf("name=%q", pkg.Name)
	}
	if !pkg.ExpiresAt.Equal(pkg.CreatedAt.Add(time.Hour)) {
		t.Fatalf("expires_at=%v created_at=%v", pkg.ExpiresAt, pkg.CreatedAt)
	}
	if len(tokens.rows) != 1 || tokens.rows[0].packageID != pkg.ID || tokens.rows[0].ttl != time.Hour {
		t.Fatalf("tokens=%+v", tokens.rows)
	}
	wantPrefix := testDownloadURLBase + "/"
	if !strings.HasPrefix(url, wantPrefix) {
		t.Fatalf("url=%q", url)
	}
	token, err := uuid.Parse(strings.TrimPrefix(url, wantPrefix))
	if err != nil || token != tokens.rows[0].token {
		t.Fatalf("url=%q token=%+v", url, tokens.rows[0])
	}
	assertZipHasCerts(t, pkg.BinaryData, refs.settings.CA.Certificate)

	downloaded, err := svc.DownloadPackage(context.Background(), token)
	if err != nil {
		t.Fatal(err)
	}
	if !downloaded.Used || downloaded.UsedAt == nil || len(downloaded.BinaryData) == 0 {
		t.Fatalf("downloaded=%+v", downloaded)
	}
	if !pkgRepo.rows[0].Used || pkgRepo.rows[0].UsedAt == nil {
		t.Fatalf("stored=%+v", pkgRepo.rows[0])
	}
	if _, err := svc.DownloadPackage(context.Background(), token); err != domain.ErrConnectionPackageNotFound {
		t.Fatalf("second download: %v", err)
	}
}

func TestCreatePackage_IncludesVideoConfigWhenEnabled(t *testing.T) {
	t.Parallel()
	refs := packageRefs(t)
	policy := testPackagePolicy()
	policy.Video = appconnection.VideoEndpoints{Enabled: true, SRTPort: 8890, TokenPort: 8443, WHEPPort: 8889}
	connRepo, pkgRepo := &memConnections{}, &memPackages{}
	svc := appconnection.NewService(connRepo, pkgRepo, &memSoftwarePackages{}, memDrones{refs}, memDMLinks{refs},
		memGCSControllers{refs}, &memCASource{settings: refs.settings}, mustCipher(t), &memDownloadTokens{}, policy)
	created, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String(), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreatePackage(context.Background(), testActor, created.ID); err != nil {
		t.Fatal(err)
	}
	got := zipEntries(t, pkgRepo.rows[0].BinaryData)
	agent, gcs := string(got["dm_link/video.yaml"]), string(got["gcs_controller/connector-video.yaml"])
	path := "dm/" + testLink.String() + "/cam0"
	for _, want := range []string{
		"address: mavlink.router.local:8890\n",
		"streamid: publish:" + path + "\n",
		"token_url: https://mavlink.router.local:8443/v1/token\n",
		"cert_file: /etc/mavlink-device-agent/certs/client.pem\n",
	} {
		if !strings.Contains(agent, want) {
			t.Fatalf("dm_link/video.yaml missing %q:\n%s", want, agent)
		}
	}
	for _, want := range []string{
		"whep_base_url: https://mavlink.router.local:8889\n",
		"path: " + path + "\n",
		// Same certificate folder as connector.yaml for GCS identifier 1001.
		`key_file: C:\ProgramData\mavlink-device-gcs-connector\1001\certs\client.key` + "\n",
	} {
		if !strings.Contains(gcs, want) {
			t.Fatalf("gcs_controller/connector-video.yaml missing %q:\n%s", want, gcs)
		}
	}
	connector := string(got["gcs_controller/connector.yaml"])
	if !strings.Contains(connector, `key_file: C:\ProgramData\mavlink-device-gcs-connector\1001\certs\client.key`) {
		t.Fatalf("connector.yaml and connector-video.yaml must share certificate paths:\n%s", connector)
	}
}

func TestCreatePackage_OmitsVideoConfigWhenDisabled(t *testing.T) {
	t.Parallel()
	connRepo, pkgRepo := &memConnections{}, &memPackages{}
	svc := newPackageService(t, connRepo, pkgRepo, &memDownloadTokens{}, packageRefs(t))
	created, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String(), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreatePackage(context.Background(), testActor, created.ID); err != nil {
		t.Fatal(err)
	}
	got := zipEntries(t, pkgRepo.rows[0].BinaryData)
	for _, name := range []string{"dm_link/video.yaml", "gcs_controller/connector-video.yaml"} {
		if _, ok := got[name]; ok {
			t.Fatalf("%s present although video is disabled", name)
		}
	}
}

func TestDownloadPackage_MissingToken(t *testing.T) {
	t.Parallel()
	svc := newPackageService(t, &memConnections{}, &memPackages{}, &memDownloadTokens{}, packageRefs(t))
	_, err := svc.DownloadPackage(context.Background(), uuid.MustParse("01900000-0000-7000-8000-0000000000ff"))
	if err != domain.ErrConnectionPackageNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestCreatePackage_IncludesLatestSoftwareBinaries(t *testing.T) {
	t.Parallel()
	connRepo := &memConnections{}
	pkgRepo := &memPackages{}
	refs := packageRefs(t)
	agentBinary := append([]byte{0x50, 0x4b, 0x03, 0x04}, []byte{0x01, 0x02, 0x03}...)
	gcsBinary := append([]byte{0x50, 0x4b, 0x03, 0x04}, []byte{0x0a, 0x0b}...)
	const (
		agentChecksum = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
		gcsChecksum   = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	)
	pkgs := &memSoftwarePackages{pkgs: []domsoftwarepackage.Package{
		softwarePkg(domsoftwarepackage.SoftwareTypeDMLink, domsoftwarepackage.OSTypeLinux, "1.2.3", agentBinary, agentChecksum),
		softwarePkg(domsoftwarepackage.SoftwareTypeGCSConnector, domsoftwarepackage.OSTypeWindows, "2.0.0", gcsBinary, gcsChecksum),
	}}
	svc := newPackageServiceWithSoftware(t, connRepo, pkgRepo, pkgs, &memDownloadTokens{}, refs)
	created, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String(), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreatePackage(context.Background(), testActor, created.ID); err != nil {
		t.Fatal(err)
	}
	got := zipEntries(t, pkgRepo.rows[0].BinaryData)
	assertZipEntry(t, got, "dm_link/mavlink-device-agent-1.2.3.zip", agentBinary)
	assertZipEntry(t, got, "dm_link/checksum.sha256", []byte(agentChecksum))
	assertZipEntry(t, got, "gcs_controller/mavlink-device-gcs-connector-2.0.0.zip", gcsBinary)
	assertZipEntry(t, got, "gcs_controller/checksum.sha256", []byte(gcsChecksum))
	assertZipHasCerts(t, pkgRepo.rows[0].BinaryData, refs.settings.CA.Certificate)
}

func TestCreatePackage_SkipsMissingOrEmptySoftwareBinaries(t *testing.T) {
	t.Parallel()
	const nonemptyChecksum = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	cases := []struct {
		name string
		pkgs *memSoftwarePackages
	}{
		{"missing", &memSoftwarePackages{}},
		{"empty_agent_binary", &memSoftwarePackages{pkgs: []domsoftwarepackage.Package{
			softwarePkg(domsoftwarepackage.SoftwareTypeDMLink, domsoftwarepackage.OSTypeLinux, "9.9.9", nil, nonemptyChecksum),
		}}},
		{"empty_gcs_checksum", &memSoftwarePackages{pkgs: []domsoftwarepackage.Package{
			softwarePkg(domsoftwarepackage.SoftwareTypeGCSConnector, domsoftwarepackage.OSTypeWindows, "9.9.9", []byte{1, 2, 3}, ""),
		}}},
		{"inactive_treated_as_missing", &memSoftwarePackages{err: domain.ErrSoftwarePackageNotFound}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			connRepo := &memConnections{}
			pkgRepo := &memPackages{}
			refs := packageRefs(t)
			svc := newPackageServiceWithSoftware(t, connRepo, pkgRepo, tc.pkgs, &memDownloadTokens{}, refs)
			created, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String(), false)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := svc.CreatePackage(context.Background(), testActor, created.ID); err != nil {
				t.Fatal(err)
			}
			for name := range zipEntries(t, pkgRepo.rows[0].BinaryData) {
				if name == "dm_link/checksum.sha256" || name == "gcs_controller/checksum.sha256" {
					t.Fatalf("unexpected checksum file %s in %s", name, tc.name)
				}
				if strings.HasPrefix(name, "dm_link/mavlink-device-agent-") || strings.HasPrefix(name, "gcs_controller/mavlink-device-gcs-connector-") {
					t.Fatalf("unexpected software binary %s", name)
				}
			}
			assertZipHasCerts(t, pkgRepo.rows[0].BinaryData, refs.settings.CA.Certificate)
		})
	}
}

func zipEntries(t *testing.T, raw []byte) map[string][]byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		got[f.Name] = body
	}
	return got
}

func TestCreatePackage_RejectsInactiveOrMissing(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		prep func(*testing.T, *memConnections, *refStore) uuid.UUID
		want error
	}{
		{"connection_missing", func(t *testing.T, _ *memConnections, _ *refStore) uuid.UUID {
			return uuid.MustParse("01900000-0000-7000-8000-0000000000ff")
		}, domain.ErrConnectionNotFound},
		{"connection_inactive", func(t *testing.T, connRepo *memConnections, refs *refStore) uuid.UUID {
			svc := newPackageService(t, connRepo, &memPackages{}, &memDownloadTokens{}, refs)
			created, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String(), false)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := svc.Deactivate(context.Background(), testActor, created.ID); err != nil {
				t.Fatal(err)
			}
			return created.ID
		}, domain.ErrInvalidConnection},
		{"link_inactive", func(t *testing.T, connRepo *memConnections, refs *refStore) uuid.UUID {
			svc := newPackageService(t, connRepo, &memPackages{}, &memDownloadTokens{}, refs)
			created, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String(), false)
			if err != nil {
				t.Fatal(err)
			}
			link := refs.links[testLink]
			link.Status = domdmlink.StatusInactive
			refs.links[testLink] = link
			return created.ID
		}, domain.ErrInvalidConnection},
		{"link_missing", func(t *testing.T, connRepo *memConnections, refs *refStore) uuid.UUID {
			svc := newPackageService(t, connRepo, &memPackages{}, &memDownloadTokens{}, refs)
			created, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String(), false)
			if err != nil {
				t.Fatal(err)
			}
			delete(refs.links, testLink)
			delete(refs.linkMaterial, testLink)
			return created.ID
		}, domain.ErrDMLinkNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			connRepo := &memConnections{}
			refs := packageRefs(t)
			id := tc.prep(t, connRepo, refs)
			_, err := newPackageService(t, connRepo, &memPackages{}, &memDownloadTokens{}, refs).CreatePackage(context.Background(), testActor, id)
			if err != tc.want {
				t.Fatalf("got %v want %v", err, tc.want)
			}
		})
	}
}

const testDownloadURLBase = "http://localhost:8080/api/management/v1/connection-packages"

func newService(repo *memConnections, refs *refStore) *appconnection.Service {
	return appconnection.NewService(repo, &memPackages{}, &memSoftwarePackages{}, memDrones{refs}, memDMLinks{refs}, memGCSControllers{refs}, &memCASource{}, &stubCipher{}, &memDownloadTokens{}, testPackagePolicy())
}

func newPackageService(t *testing.T, repo *memConnections, packages *memPackages, tokens *memDownloadTokens, refs *refStore) *appconnection.Service {
	t.Helper()
	return newPackageServiceWithSoftware(t, repo, packages, &memSoftwarePackages{}, tokens, refs)
}

func newPackageServiceWithSoftware(
	t *testing.T,
	repo *memConnections,
	packages *memPackages,
	software appconnection.SoftwareBinarySource,
	tokens *memDownloadTokens,
	refs *refStore,
) *appconnection.Service {
	t.Helper()
	return appconnection.NewService(repo, packages, software, memDrones{refs}, memDMLinks{refs}, memGCSControllers{refs}, &memCASource{settings: refs.settings}, mustCipher(t), tokens, testPackagePolicy())
}

func assertZipEntry(t *testing.T, got map[string][]byte, path string, want []byte) {
	t.Helper()
	if string(got[path]) != string(want) {
		t.Fatalf("%s=%v", path, got[path])
	}
}

func testPackagePolicy() appconnection.Policy {
	return appconnection.Policy{
		DownloadURLBase:  testDownloadURLBase,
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

type memSoftwarePackages struct {
	pkgs []domsoftwarepackage.Package
	err  error
}

func softwarePkg(
	softwareType domsoftwarepackage.SoftwareType,
	osType domsoftwarepackage.OSType,
	version string,
	binary []byte,
	checksum string,
) domsoftwarepackage.Package {
	return domsoftwarepackage.Package{
		ID:           uuid.Must(uuid.NewV7()),
		SoftwareType: softwareType,
		OSType:       osType,
		Version:      version,
		Status:       domsoftwarepackage.StatusActive,
		IsLatest:     true,
		FileFormat:   domsoftwarepackage.FileFormatZIP,
		Checksum:     checksum,
		BinaryData:   binary,
	}
}

func (m *memSoftwarePackages) GetLatestWithBinary(
	_ context.Context,
	softwareType domsoftwarepackage.SoftwareType,
	osType domsoftwarepackage.OSType,
) (domsoftwarepackage.Package, error) {
	if m.err != nil {
		return domsoftwarepackage.Package{}, m.err
	}
	for _, pkg := range m.pkgs {
		if pkg.SoftwareType == softwareType && pkg.OSType == osType {
			return pkg, nil
		}
	}
	return domsoftwarepackage.Package{}, domain.ErrSoftwarePackageNotFound
}

type refStore struct {
	drones       map[uuid.UUID]domdrone.Drone
	links        map[uuid.UUID]domdmlink.Link
	gcs          map[uuid.UUID]domgcscontroller.Controller
	linkMaterial map[uuid.UUID]sealedMaterial
	gcsMaterial  map[uuid.UUID]sealedMaterial
	settings     domsettings.Settings
}

type sealedMaterial struct {
	enc   []byte
	keyID string
}

func activeRefs() *refStore {
	return &refStore{
		drones: map[uuid.UUID]domdrone.Drone{
			testDrone: {ID: testDrone, DisplayName: "alpha-1", Status: domdrone.StatusActive},
		},
		links: map[uuid.UUID]domdmlink.Link{
			testLink: {
				ID: testLink, DisplayName: "link-1", IdentifierID: 1000, Status: domdmlink.StatusActive,
			},
		},
		gcs: map[uuid.UUID]domgcscontroller.Controller{
			testGCS: {
				ID: testGCS, DisplayName: "ctrl-1", IdentifierID: 1001,
				IP: "127.0.0.1", Port: 5760, Status: domgcscontroller.StatusActive,
			},
		},
		linkMaterial: map[uuid.UUID]sealedMaterial{},
		gcsMaterial:  map[uuid.UUID]sealedMaterial{},
	}
}

func packageRefs(t *testing.T) *refStore {
	t.Helper()
	cipher := mustCipher(t)
	issued, err := appcert.NewIssuer().IssueCA()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	refs := activeRefs()
	refs.settings = domsettings.Settings{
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
	}
	refs.linkMaterial[testLink] = mustSealClient(t, cipher, appcrypto.DMLinkMaterialAAD, "dm-cert", "dm-key")
	refs.gcsMaterial[testGCS] = mustSealClient(t, cipher, appcrypto.GCSControllerMaterialAAD, "gcs-cert", "gcs-key")
	return refs
}

func mustSealClient(t *testing.T, cipher *appcrypto.SettingsCipher, aad []byte, cert, key string) sealedMaterial {
	t.Helper()
	plain, err := json.Marshal(map[string]string{"certificate": cert, "private_key": key})
	if err != nil {
		t.Fatal(err)
	}
	enc, err := cipher.Encrypt(plain, aad)
	if err != nil {
		t.Fatal(err)
	}
	return sealedMaterial{enc: enc, keyID: cipher.KeyID()}
}

func mustCipher(t *testing.T) *appcrypto.SettingsCipher {
	t.Helper()
	cipher, err := appcrypto.NewSettingsCipher(testSettingsKey, "v1")
	if err != nil {
		t.Fatal(err)
	}
	return cipher
}

func assertZipInstallScripts(t *testing.T, got map[string]string) {
	t.Helper()
	if strings.TrimSpace(got["dm_link/install.sh"]) == "" {
		t.Fatal("missing or empty dm_link/install.sh")
	}
	if strings.TrimSpace(got["gcs_controller/install.ps1"]) == "" {
		t.Fatal("missing or empty gcs_controller/install.ps1")
	}
	if strings.TrimSpace(got["gcs_controller/install.cmd"]) == "" {
		t.Fatal("missing or empty gcs_controller/install.cmd")
	}
	if _, ok := got["gcs_controller/uninstall.ps1"]; ok {
		t.Fatal("gcs_controller must not include uninstall.ps1")
	}
	if _, ok := got["gcs_controller/install.sh"]; ok {
		t.Fatal("gcs_controller must not include install.sh")
	}
}

func assertZipHasCerts(t *testing.T, raw []byte, caPEM string) {
	t.Helper()
	entries := zipEntries(t, raw)
	got := make(map[string]string, len(entries))
	for name, body := range entries {
		got[name] = string(body)
	}
	want := map[string]string{
		"dm_link/ca.pem":            caPEM,
		"dm_link/client.pem":        "dm-cert",
		"dm_link/client.key":        "dm-key",
		"gcs_controller/ca.pem":     caPEM,
		"gcs_controller/client.pem": "gcs-cert",
		"gcs_controller/client.key": "gcs-key",
	}
	for path, content := range want {
		if got[path] != content {
			t.Fatalf("%s=%q want %q", path, got[path], content)
		}
	}
	assertZipInstallScripts(t, got)
	agent := got["dm_link/agent.yaml"]
	for _, wantLine := range []string{
		"router: mavlink.router.local:8086",
		"server_name: mavlink.router.local",
		"ca_file: /etc/mavlink-device-agent/certs/ca.pem",
		"cert_file: /etc/mavlink-device-agent/certs/client.pem",
		"key_file: /etc/mavlink-device-agent/certs/client.key",
		"id: " + testLink.String(),
		"mode: serial",
		"device: /dev/ttyACM0",
		"baud: 115200",
		"identifier: 1000",
	} {
		if !strings.Contains(agent, wantLine) {
			t.Fatalf("agent.yaml missing %q\n%s", wantLine, agent)
		}
	}
	connector := got["gcs_controller/connector.yaml"]
	for _, wantLine := range []string{
		"router: mavlink.router.local:8086",
		"server_name: mavlink.router.local",
		`ca_file: C:\ProgramData\mavlink-device-gcs-connector\1001\certs\ca.pem`,
		`cert_file: C:\ProgramData\mavlink-device-gcs-connector\1001\certs\client.pem`,
		`key_file: C:\ProgramData\mavlink-device-gcs-connector\1001\certs\client.key`,
		"id: " + testGCS.String(),
		"device: " + testLink.String(),
		"listen: 127.0.0.1:5760",
		"gcs: 1001",
		"dm_link: 1000",
	} {
		if !strings.Contains(connector, wantLine) {
			t.Fatalf("connector.yaml missing %q\n%s", wantLine, connector)
		}
	}
}

type stubPolicyPublisher struct {
	calls int
	actor uuid.UUID
	err   error
}

func (s *stubPolicyPublisher) Publish(_ context.Context, actor uuid.UUID) (dompolicy.Publication, error) {
	s.calls++
	s.actor = actor
	return dompolicy.Publication{}, s.err
}

func withInactiveDrone() *refStore {
	refs := activeRefs()
	refs.drones[testDrone] = domdrone.Drone{ID: testDrone, Status: domdrone.StatusInactive}
	return refs
}

func withInactiveLink() *refStore {
	refs := activeRefs()
	refs.links[testLink] = domdmlink.Link{ID: testLink, Status: domdmlink.StatusInactive}
	return refs
}

func withInactiveGCS() *refStore {
	refs := activeRefs()
	refs.gcs[testGCS] = domgcscontroller.Controller{ID: testGCS, Status: domgcscontroller.StatusInactive}
	return refs
}

func withDeletedDrone() *refStore {
	now := time.Now().UTC()
	refs := activeRefs()
	refs.drones[testDrone] = domdrone.Drone{ID: testDrone, Status: domdrone.StatusActive, DeletedAt: &now}
	return refs
}

func withDeletedLink() *refStore {
	now := time.Now().UTC()
	refs := activeRefs()
	refs.links[testLink] = domdmlink.Link{ID: testLink, Status: domdmlink.StatusActive, DeletedAt: &now}
	return refs
}

func withDeletedGCS() *refStore {
	now := time.Now().UTC()
	refs := activeRefs()
	refs.gcs[testGCS] = domgcscontroller.Controller{ID: testGCS, Status: domgcscontroller.StatusActive, DeletedAt: &now}
	return refs
}

type memConnections struct {
	rows []domconnection.Connection
	last domconnection.ListFilter
}

func (m *memConnections) Create(_ context.Context, c domconnection.Connection) error {
	for _, row := range m.rows {
		if row.DMLinkID == c.DMLinkID {
			return domain.ErrConnectionConflict
		}
	}
	m.rows = append(m.rows, c)
	return nil
}

func (m *memConnections) Update(_ context.Context, c domconnection.Connection) error {
	for i, row := range m.rows {
		if row.ID == c.ID {
			for j, other := range m.rows {
				if j != i && other.DMLinkID == c.DMLinkID {
					return domain.ErrConnectionConflict
				}
			}
			m.rows[i] = c
			return nil
		}
	}
	return domain.ErrConnectionNotFound
}

func (m *memConnections) Get(_ context.Context, id uuid.UUID) (domconnection.Connection, error) {
	for _, row := range m.rows {
		if row.ID == id {
			return row, nil
		}
	}
	return domconnection.Connection{}, domain.ErrConnectionNotFound
}

func (m *memConnections) List(_ context.Context, filter domconnection.ListFilter) ([]domconnection.ListItem, int, error) {
	m.last = filter
	out := make([]domconnection.ListItem, 0, len(m.rows))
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
	total := len(out)
	if filter.Offset >= total {
		return nil, total, nil
	}
	end := filter.Offset + filter.Limit
	if end > total {
		end = total
	}
	return out[filter.Offset:end], total, nil
}

func (m *memConnections) ListAll(context.Context) ([]domconnection.Connection, error) {
	return append([]domconnection.Connection(nil), m.rows...), nil
}

type memDrones struct{ *refStore }

func (m memDrones) Create(context.Context, domdrone.Drone) error { return nil }
func (m memDrones) Update(context.Context, domdrone.Drone) error {
	return domain.ErrDroneNotFound
}
func (m memDrones) Get(_ context.Context, id uuid.UUID) (domdrone.Drone, error) {
	got, ok := m.drones[id]
	if !ok || got.DeletedAt != nil {
		return domdrone.Drone{}, domain.ErrDroneNotFound
	}
	return got, nil
}
func (m memDrones) List(context.Context, domdrone.ListFilter) ([]domdrone.Drone, int, error) {
	return nil, 0, nil
}

type memDMLinks struct{ *refStore }

func (m memDMLinks) Create(context.Context, domdmlink.Link, []byte, string) error { return nil }
func (m memDMLinks) Update(context.Context, domdmlink.Link) error {
	return domain.ErrDMLinkNotFound
}
func (m memDMLinks) Get(_ context.Context, id uuid.UUID) (domdmlink.Link, error) {
	got, ok := m.links[id]
	if !ok || got.DeletedAt != nil {
		return domdmlink.Link{}, domain.ErrDMLinkNotFound
	}
	return got, nil
}
func (m memDMLinks) GetMaterial(_ context.Context, id uuid.UUID) (domdmlink.Link, []byte, string, error) {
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
func (m memDMLinks) List(context.Context, domdmlink.ListFilter) ([]domdmlink.Link, int, error) {
	return nil, 0, nil
}
func (m memDMLinks) ListAll(context.Context) ([]domdmlink.Link, error) {
	return nil, nil
}

type memGCSControllers struct{ *refStore }

func (m memGCSControllers) Create(context.Context, domgcscontroller.Controller, []byte, string) error {
	return nil
}
func (m memGCSControllers) Update(context.Context, domgcscontroller.Controller) error {
	return domain.ErrGCSControllerNotFound
}
func (m memGCSControllers) Get(_ context.Context, id uuid.UUID) (domgcscontroller.Controller, error) {
	got, ok := m.gcs[id]
	if !ok || got.DeletedAt != nil {
		return domgcscontroller.Controller{}, domain.ErrGCSControllerNotFound
	}
	return got, nil
}
func (m memGCSControllers) GetMaterial(_ context.Context, id uuid.UUID) (domgcscontroller.Controller, []byte, string, error) {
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
func (m memGCSControllers) List(context.Context, domgcscontroller.ListFilter) ([]domgcscontroller.Controller, int, error) {
	return nil, 0, nil
}
func (m memGCSControllers) ListAll(context.Context) ([]domgcscontroller.Controller, error) {
	return nil, nil
}

type memPackages struct {
	rows []domconnection.Package
}

func (m *memPackages) Create(_ context.Context, pkg domconnection.Package) error {
	m.rows = append(m.rows, pkg)
	return nil
}

func (m *memPackages) GetWithBinary(_ context.Context, id uuid.UUID) (domconnection.Package, error) {
	for _, row := range m.rows {
		if row.ID == id {
			out := row
			out.BinaryData = append([]byte(nil), row.BinaryData...)
			return out, nil
		}
	}
	return domconnection.Package{}, domain.ErrConnectionPackageNotFound
}

func (m *memPackages) MarkUsed(_ context.Context, pkg domconnection.Package) error {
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

type memDownloadTokens struct {
	rows []memDownloadToken
}

type memDownloadToken struct {
	token     uuid.UUID
	packageID uuid.UUID
	ttl       time.Duration
}

func (m *memDownloadTokens) Save(_ context.Context, token, packageID uuid.UUID, ttl time.Duration) error {
	m.rows = append(m.rows, memDownloadToken{token: token, packageID: packageID, ttl: ttl})
	return nil
}

func (m *memDownloadTokens) Get(_ context.Context, token uuid.UUID) (uuid.UUID, bool, error) {
	for _, row := range m.rows {
		if row.token == token {
			return row.packageID, true, nil
		}
	}
	return uuid.Nil, false, nil
}

type memCASource struct {
	settings domsettings.Settings
}

func (m *memCASource) GetMaterial(context.Context) (domsettings.Settings, error) {
	return m.settings, nil
}

type stubCipher struct{}

func (stubCipher) Decrypt([]byte, string, []byte) ([]byte, error) {
	return nil, appcrypto.ErrSettingsUnavailable
}
