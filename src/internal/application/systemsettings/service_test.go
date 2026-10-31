package systemsettings_test

import (
	"context"
	"testing"
	"time"

	appsystemsettings "mavlink-device-management-service/internal/application/systemsettings"
	"mavlink-device-management-service/internal/domain"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
)

func TestGet_ReturnsPublicView(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC().Truncate(time.Second)
	repo := &memSettings{view: domsettings.PublicView{
		RouterAddress: "127.0.0.1:5760",
		CreatedAt:     now,
		UpdatedAt:     now,
	}}
	svc := appsystemsettings.NewService(repo)
	got, err := svc.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got != repo.view {
		t.Fatalf("got=%+v", got)
	}
}

func TestGet_NotFound(t *testing.T) {
	t.Parallel()
	svc := appsystemsettings.NewService(&memSettings{err: domain.ErrSystemSettingsNotFound})
	if _, err := svc.Get(context.Background()); err != domain.ErrSystemSettingsNotFound {
		t.Fatalf("got %v", err)
	}
}

type memSettings struct {
	view domsettings.PublicView
	err  error
}

func (m *memSettings) Get(context.Context) (domsettings.PublicView, error) {
	if m.err != nil {
		return domsettings.PublicView{}, m.err
	}
	return m.view, nil
}
