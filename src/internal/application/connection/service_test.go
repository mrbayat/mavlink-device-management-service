package connection_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	appconnection "mavlink-device-management-service/internal/application/connection"
	"mavlink-device-management-service/internal/domain"
	domconnection "mavlink-device-management-service/internal/domain/connection"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
	domdrone "mavlink-device-management-service/internal/domain/drone"
	domgcscontroller "mavlink-device-management-service/internal/domain/gcscontroller"
)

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
	got, err := svc.Create(context.Background(), testActor, " note ", testDrone.String(), testLink.String(), testGCS.String())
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
	if _, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String()); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String())
	if err != domain.ErrConnectionConflict {
		t.Fatalf("got %v", err)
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
			_, err := svc.Create(context.Background(), testActor, "", tc.drone, tc.link, tc.gcs)
			if err != tc.want {
				t.Fatalf("got %v want %v", err, tc.want)
			}
		})
	}
}

func TestGet_ReturnsConnection(t *testing.T) {
	t.Parallel()
	svc := newService(&memConnections{}, activeRefs())
	created, err := svc.Create(context.Background(), testActor, "note", testDrone.String(), testLink.String(), testGCS.String())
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
	first, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String())
	if err != nil {
		t.Fatal(err)
	}
	secondLink := uuid.MustParse("01900000-0000-7000-8000-0000000000c2")
	refs := activeRefs()
	refs.links[secondLink] = domdmlink.Link{ID: secondLink, Status: domdmlink.StatusActive}
	svc2 := newService(repo, refs)
	second, err := svc2.Create(context.Background(), testActor, "", testDrone.String(), secondLink.String(), testGCS.String())
	if err != nil {
		t.Fatal(err)
	}
	page1, err := svc.List(context.Background(), appconnection.ListInput{Limit: 1, Page: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(page1) != 1 || page1[0].ID != first.ID {
		t.Fatalf("page1=%+v", page1)
	}
	page2, err := svc.List(context.Background(), appconnection.ListInput{Limit: 1, Page: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(page2) != 1 || page2[0].ID != second.ID {
		t.Fatalf("page2=%+v", page2)
	}
}

func TestDeactivateActivate_TogglesStatus(t *testing.T) {
	t.Parallel()
	repo := &memConnections{}
	svc := newService(repo, activeRefs())
	created, err := svc.Create(context.Background(), testActor, "", testDrone.String(), testLink.String(), testGCS.String())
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

func newService(repo *memConnections, refs *refStore) *appconnection.Service {
	return appconnection.NewService(repo, memDrones{refs}, memDMLinks{refs}, memGCSControllers{refs})
}

type refStore struct {
	drones map[uuid.UUID]domdrone.Drone
	links  map[uuid.UUID]domdmlink.Link
	gcs    map[uuid.UUID]domgcscontroller.Controller
}

func activeRefs() *refStore {
	return &refStore{
		drones: map[uuid.UUID]domdrone.Drone{testDrone: {ID: testDrone, Status: domdrone.StatusActive}},
		links:  map[uuid.UUID]domdmlink.Link{testLink: {ID: testLink, Status: domdmlink.StatusActive}},
		gcs:    map[uuid.UUID]domgcscontroller.Controller{testGCS: {ID: testGCS, Status: domgcscontroller.StatusActive}},
	}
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

func (m *memConnections) List(_ context.Context, filter domconnection.ListFilter) ([]domconnection.ListItem, error) {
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
	if filter.Offset >= len(out) {
		return nil, nil
	}
	end := filter.Offset + filter.Limit
	if end > len(out) {
		end = len(out)
	}
	return out[filter.Offset:end], nil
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
func (m memDrones) List(context.Context, domdrone.ListFilter) ([]domdrone.Drone, error) {
	return nil, nil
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
func (m memDMLinks) GetMaterial(context.Context, uuid.UUID) (domdmlink.Link, []byte, string, error) {
	return domdmlink.Link{}, nil, "", domain.ErrDMLinkNotFound
}
func (m memDMLinks) List(context.Context, domdmlink.ListFilter) ([]domdmlink.Link, error) {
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
func (m memGCSControllers) GetMaterial(context.Context, uuid.UUID) (domgcscontroller.Controller, []byte, string, error) {
	return domgcscontroller.Controller{}, nil, "", domain.ErrGCSControllerNotFound
}
func (m memGCSControllers) List(context.Context, domgcscontroller.ListFilter) ([]domgcscontroller.Controller, error) {
	return nil, nil
}
