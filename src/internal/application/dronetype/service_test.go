package dronetype_test

import (
	"context"
	"testing"
	"time"

	appdronetype "mavlink-device-management-service/internal/application/dronetype"
	"mavlink-device-management-service/internal/domain/dronetype"
)

func TestList_ReturnsAll(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC()
	repo := &memDroneTypes{rows: []dronetype.DroneType{
		{Name: dronetype.NameFixedWing, CreatedAt: now, UpdatedAt: now},
		{Name: dronetype.NameMultirotor, CreatedAt: now, UpdatedAt: now},
		{Name: dronetype.NameVTOL, CreatedAt: now, UpdatedAt: now},
	}}
	svc := appdronetype.NewService(repo)
	got, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got=%+v", got)
	}
	if got[0].Name != dronetype.NameFixedWing || got[2].Name != dronetype.NameVTOL {
		t.Fatalf("order=%+v", got)
	}
}

type memDroneTypes struct {
	rows []dronetype.DroneType
}

func (m *memDroneTypes) List(context.Context) ([]dronetype.DroneType, error) {
	out := make([]dronetype.DroneType, len(m.rows))
	copy(out, m.rows)
	return out, nil
}

func (m *memDroneTypes) Exists(_ context.Context, name string) (bool, error) {
	for _, row := range m.rows {
		if row.Name == name {
			return true, nil
		}
	}
	return false, nil
}
