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

type memDrones struct {
	rows []domdrone.Drone
}

func (m *memDrones) Create(_ context.Context, d domdrone.Drone) error {
	m.rows = append(m.rows, d)
	return nil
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
