package gcscontroller

import (
	"strings"
	"testing"

	domgcscontroller "mavlink-device-management-service/internal/domain/gcscontroller"
)

func TestGCSControllerListQuery_FiltersAndOrder(t *testing.T) {
	q, args := gcsControllerListQuery(domgcscontroller.ListFilter{
		Status:       domgcscontroller.StatusActive,
		DisplayName:  "ctrl_1%",
		IdentifierID: 1,
		Limit:        20,
		Offset:       40,
	})
	if !strings.Contains(q, "deleted_at IS NULL") {
		t.Fatalf("soft-delete filter: %s", q)
	}
	if !strings.Contains(q, "ORDER BY created_at ASC, id ASC") {
		t.Fatalf("order: %s", q)
	}
	if !strings.Contains(q, "status = $") || !strings.Contains(q, "identifier_id = $") {
		t.Fatalf("exact filters: %s", q)
	}
	if !strings.Contains(q, `display_name LIKE $`) || !strings.Contains(q, `ESCAPE '\'`) {
		t.Fatalf("like filter: %s", q)
	}
	if strings.Contains(q, "material_enc") || strings.Contains(q, "enc_key_id") {
		t.Fatalf("list must omit sealed material: %s", q)
	}
	if args[0] != "ACTIVE" || args[1] != `%ctrl\_1\%%` || args[2] != int64(1) {
		t.Fatalf("filter args=%v", args[:3])
	}
	if args[3] != 20 || args[4] != 40 {
		t.Fatalf("limit/offset=%v", args[3:])
	}
}

func TestGCSControllerListQuery_NoFilters(t *testing.T) {
	q, args := gcsControllerListQuery(domgcscontroller.ListFilter{Limit: 10, Offset: 0})
	if !strings.Contains(q, "WHERE deleted_at IS NULL") {
		t.Fatalf("soft-delete filter: %s", q)
	}
	if args[0] != 10 || args[1] != 0 {
		t.Fatalf("args=%v", args)
	}
}
