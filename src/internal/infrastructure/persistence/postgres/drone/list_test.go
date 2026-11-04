package drone

import (
	"strings"
	"testing"

	domdrone "mavlink-device-management-service/internal/domain/drone"
)

func TestDroneListQuery_FiltersAndOrder(t *testing.T) {
	q, args := droneListQuery(domdrone.ListFilter{
		Type:        "VTOL",
		Status:      domdrone.StatusActive,
		DisplayName: "alpha_1%",
		Limit:       20,
		Offset:      40,
	})
	if !strings.Contains(q, "deleted_at IS NULL") {
		t.Fatalf("soft-delete filter: %s", q)
	}
	if !strings.Contains(q, "ORDER BY created_at ASC, id ASC") {
		t.Fatalf("order: %s", q)
	}
	if !strings.Contains(q, "drone_type = $") || !strings.Contains(q, "status = $") {
		t.Fatalf("exact filters: %s", q)
	}
	if !strings.Contains(q, `display_name LIKE $`) || !strings.Contains(q, `ESCAPE '\'`) {
		t.Fatalf("like filter: %s", q)
	}
	if args[0] != "VTOL" || args[1] != "ACTIVE" {
		t.Fatalf("filter args=%v", args[:2])
	}
	if args[2] != `%alpha\_1\%%` {
		t.Fatalf("like arg=%v", args[2])
	}
	if args[3] != 20 || args[4] != 40 {
		t.Fatalf("limit/offset=%v", args[3:])
	}
}

func TestDroneListQuery_NoFilters(t *testing.T) {
	q, args := droneListQuery(domdrone.ListFilter{Limit: 10, Offset: 0})
	if !strings.Contains(q, "WHERE deleted_at IS NULL") {
		t.Fatalf("soft-delete filter: %s", q)
	}
	if args[0] != 10 || args[1] != 0 {
		t.Fatalf("args=%v", args)
	}
}
