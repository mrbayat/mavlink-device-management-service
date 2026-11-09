package drone_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	appdrone "mavlink-device-management-service/internal/application/drone"
	"mavlink-device-management-service/internal/domain"
	domdrone "mavlink-device-management-service/internal/domain/drone"
	"mavlink-device-management-service/internal/domain/dronetype"
)

var testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")

func TestCreate_PersistsActiveDrone(t *testing.T) {
	t.Parallel()
	repo := &memDrones{}
	types := &memDroneTypes{names: map[string]bool{dronetype.NameVTOL: true}}
	svc := appdrone.NewService(repo, types)
	got, err := svc.Create(context.Background(), testActor, " alpha-1 ", dronetype.NameVTOL, "  note  ")
	if err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "alpha-1" || got.Type != dronetype.NameVTOL || got.Description != "note" {
		t.Fatalf("got=%+v", got)
	}
	if got.Status != domdrone.StatusActive || got.CreatedBy != testActor {
		t.Fatalf("status/actor=%+v", got)
	}
	if len(repo.rows) != 1 || repo.rows[0].ID != got.ID {
		t.Fatalf("repo=%+v", repo.rows)
	}
}

func TestCreate_RejectsUnknownType(t *testing.T) {
	t.Parallel()
	svc := appdrone.NewService(&memDrones{}, &memDroneTypes{names: map[string]bool{}})
	_, err := svc.Create(context.Background(), testActor, "alpha-1", "UNKNOWN", "")
	if err != domain.ErrInvalidDroneType {
		t.Fatalf("got %v", err)
	}
}

func TestCreate_RejectsInvalidInput(t *testing.T) {
	t.Parallel()
	svc := appdrone.NewService(&memDrones{}, &memDroneTypes{names: map[string]bool{dronetype.NameVTOL: true}})
	_, err := svc.Create(context.Background(), testActor, strings.Repeat("n", 51), dronetype.NameVTOL, "")
	if err != domain.ErrInvalidDisplayName {
		t.Fatalf("got %v", err)
	}
	_, err = svc.Create(context.Background(), testActor, "alpha-1", dronetype.NameVTOL, strings.Repeat("d", 501))
	if err != domain.ErrInvalidDescription {
		t.Fatalf("got %v", err)
	}
}

func TestList_AppliesFiltersAndOffset(t *testing.T) {
	t.Parallel()
	repo := &memDrones{rows: []domdrone.Drone{
		{DisplayName: "alpha-1", Type: dronetype.NameVTOL, Status: domdrone.StatusActive},
		{DisplayName: "beta-2", Type: dronetype.NameFixedWing, Status: domdrone.StatusInactive},
		{DisplayName: "alpha-3", Type: dronetype.NameVTOL, Status: domdrone.StatusActive},
	}}
	svc := appdrone.NewService(repo, &memDroneTypes{names: map[string]bool{dronetype.NameVTOL: true}})
	got, _, err := svc.List(context.Background(), appdrone.ListInput{
		Limit: 1, Page: 2, Type: dronetype.NameVTOL, Status: "ACTIVE", DisplayName: "alpha",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].DisplayName != "alpha-3" {
		t.Fatalf("got=%+v", got)
	}
	if repo.last.Type != dronetype.NameVTOL || repo.last.Status != domdrone.StatusActive {
		t.Fatalf("filter=%+v", repo.last)
	}
	if repo.last.DisplayName != "alpha" || repo.last.Limit != 1 || repo.last.Offset != 1 {
		t.Fatalf("page=%+v", repo.last)
	}
}

func TestList_RejectsUnknownType(t *testing.T) {
	t.Parallel()
	svc := appdrone.NewService(&memDrones{}, &memDroneTypes{names: map[string]bool{}})
	_, _, err := svc.List(context.Background(), appdrone.ListInput{Limit: 10, Page: 1, Type: "UNKNOWN"})
	if err != domain.ErrInvalidDroneType {
		t.Fatalf("got %v", err)
	}
}

func TestList_RejectsInvalidStatus(t *testing.T) {
	t.Parallel()
	svc := appdrone.NewService(&memDrones{}, &memDroneTypes{})
	_, _, err := svc.List(context.Background(), appdrone.ListInput{Limit: 10, Page: 1, Status: "FLYING"})
	if err != domain.ErrInvalidStatus {
		t.Fatalf("got %v", err)
	}
}

func TestDeactivateActivate_Lifecycle(t *testing.T) {
	t.Parallel()
	svc, repo := newVTOLService()
	created := mustCreateDrone(t, svc)

	got, err := svc.Deactivate(context.Background(), testActor, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domdrone.StatusInactive || got.DeactivatedAt == nil || got.DeactivatedBy == nil {
		t.Fatalf("got=%+v", got)
	}
	stored, err := repo.Get(context.Background(), created.ID)
	if err != nil || stored.Status != domdrone.StatusInactive {
		t.Fatalf("stored=%+v err=%v", stored, err)
	}
	if _, err := svc.Deactivate(context.Background(), testActor, created.ID); err != domain.ErrDroneAlreadyInactive {
		t.Fatalf("got %v", err)
	}

	activated, err := svc.Activate(context.Background(), testActor, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if activated.Status != domdrone.StatusActive || activated.DeactivatedAt != nil || activated.DeactivatedBy != nil {
		t.Fatalf("activated=%+v", activated)
	}
	if _, err := svc.Activate(context.Background(), testActor, created.ID); err != domain.ErrDroneAlreadyActive {
		t.Fatalf("got %v", err)
	}
}

func TestActivate_NotFound(t *testing.T) {
	t.Parallel()
	svc := appdrone.NewService(&memDrones{}, &memDroneTypes{})
	_, err := svc.Activate(context.Background(), testActor, uuid.MustParse("01900000-0000-7000-8000-0000000000ff"))
	if err != domain.ErrDroneNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestGet_ReturnsDrone(t *testing.T) {
	t.Parallel()
	svc, _ := newVTOLService()
	created := mustCreateDrone(t, svc)
	got, err := svc.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != created.ID || got.DisplayName != created.DisplayName {
		t.Fatalf("got=%+v", got)
	}
}

func TestGet_NotFound(t *testing.T) {
	t.Parallel()
	svc := appdrone.NewService(&memDrones{}, &memDroneTypes{})
	_, err := svc.Get(context.Background(), uuid.MustParse("01900000-0000-7000-8000-0000000000ff"))
	if err != domain.ErrDroneNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestDelete_SoftDeletesAndHides(t *testing.T) {
	t.Parallel()
	svc, repo := newVTOLService()
	created := mustCreateDrone(t, svc)
	if err := svc.Delete(context.Background(), testActor, created.ID); err != nil {
		t.Fatal(err)
	}
	if len(repo.rows) != 1 || repo.rows[0].DeletedAt == nil || repo.rows[0].DeletedBy == nil {
		t.Fatalf("stored=%+v", repo.rows)
	}
	if _, err := repo.Get(context.Background(), created.ID); err != domain.ErrDroneNotFound {
		t.Fatalf("get after delete: %v", err)
	}
	if err := svc.Delete(context.Background(), testActor, created.ID); err != domain.ErrDroneNotFound {
		t.Fatalf("second delete: %v", err)
	}
}

func TestUpdate_PersistsFields(t *testing.T) {
	t.Parallel()
	svc, repo := newCatalogService()
	created := mustCreateDrone(t, svc)
	got, err := svc.Update(context.Background(), testActor, created.ID, " beta-2 ", dronetype.NameFixedWing, "  note  ")
	if err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != "beta-2" || got.Type != dronetype.NameFixedWing || got.Description != "note" {
		t.Fatalf("got=%+v", got)
	}
	if got.Status != domdrone.StatusActive {
		t.Fatalf("status=%s", got.Status)
	}
	stored, err := repo.Get(context.Background(), created.ID)
	if err != nil || stored.DisplayName != "beta-2" || stored.Type != dronetype.NameFixedWing {
		t.Fatalf("stored=%+v err=%v", stored, err)
	}
}

func TestUpdate_RejectsUnknownType(t *testing.T) {
	t.Parallel()
	svc, _ := newVTOLService()
	created := mustCreateDrone(t, svc)
	_, err := svc.Update(context.Background(), testActor, created.ID, "alpha-1", "UNKNOWN", "")
	if err != domain.ErrInvalidDroneType {
		t.Fatalf("got %v", err)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	t.Parallel()
	svc, _ := newVTOLService()
	_, err := svc.Update(context.Background(), testActor, uuid.MustParse("01900000-0000-7000-8000-0000000000ff"), "alpha-1", dronetype.NameVTOL, "")
	if err != domain.ErrDroneNotFound {
		t.Fatalf("got %v", err)
	}
}

func newVTOLService() (*appdrone.Service, *memDrones) {
	repo := &memDrones{}
	return appdrone.NewService(repo, &memDroneTypes{names: map[string]bool{dronetype.NameVTOL: true}}), repo
}

func newCatalogService() (*appdrone.Service, *memDrones) {
	repo := &memDrones{}
	return appdrone.NewService(repo, &memDroneTypes{names: map[string]bool{
		dronetype.NameVTOL: true, dronetype.NameFixedWing: true, dronetype.NameMultirotor: true,
	}}), repo
}

func mustCreateDrone(t *testing.T, svc *appdrone.Service) domdrone.Drone {
	t.Helper()
	created, err := svc.Create(context.Background(), testActor, "alpha-1", dronetype.NameVTOL, "")
	if err != nil {
		t.Fatal(err)
	}
	return created
}

type memDrones struct {
	rows []domdrone.Drone
	last domdrone.ListFilter
}

func (m *memDrones) Create(_ context.Context, d domdrone.Drone) error {
	m.rows = append(m.rows, d)
	return nil
}

func (m *memDrones) Update(_ context.Context, d domdrone.Drone) error {
	for i, row := range m.rows {
		if row.ID == d.ID && row.DeletedAt == nil {
			m.rows[i] = d
			return nil
		}
	}
	return domain.ErrDroneNotFound
}

func (m *memDrones) Get(_ context.Context, id uuid.UUID) (domdrone.Drone, error) {
	for _, row := range m.rows {
		if row.ID == id && row.DeletedAt == nil {
			return row, nil
		}
	}
	return domdrone.Drone{}, domain.ErrDroneNotFound
}

func (m *memDrones) List(_ context.Context, filter domdrone.ListFilter) ([]domdrone.Drone, int, error) {
	m.last = filter
	var out []domdrone.Drone
	for _, row := range m.rows {
		if row.DeletedAt != nil {
			continue
		}
		if filter.Type != "" && row.Type != filter.Type {
			continue
		}
		if filter.Status != "" && row.Status != filter.Status {
			continue
		}
		if filter.DisplayName != "" && !strings.Contains(row.DisplayName, filter.DisplayName) {
			continue
		}
		out = append(out, row)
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

type memDroneTypes struct {
	names map[string]bool
}

func (m *memDroneTypes) List(context.Context) ([]dronetype.DroneType, error) {
	return nil, nil
}

func (m *memDroneTypes) Exists(_ context.Context, name string) (bool, error) {
	return m.names[name], nil
}
