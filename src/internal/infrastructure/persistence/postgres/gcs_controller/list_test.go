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
	if !strings.Contains(q, "gcs_controllers.deleted_at IS NULL") {
		t.Fatalf("soft-delete filter: %s", q)
	}
	if !strings.Contains(q, "LEFT JOIN presence_endpoint_status pes") {
		t.Fatalf("presence join: %s", q)
	}
	if !strings.Contains(q, "endpoint_type = 'gcs_controller'") {
		t.Fatalf("endpoint type: %s", q)
	}
	if !strings.Contains(q, "ORDER BY COALESCE(pes.online, FALSE) DESC, gcs_controllers.created_at ASC, gcs_controllers.id ASC") {
		t.Fatalf("order: %s", q)
	}
	if !strings.Contains(q, "gcs_controllers.status = $") || !strings.Contains(q, "gcs_controllers.identifier_id = $") {
		t.Fatalf("exact filters: %s", q)
	}
	if !strings.Contains(q, `gcs_controllers.display_name LIKE $`) || !strings.Contains(q, `ESCAPE '\'`) {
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

func TestGCSControllerListQuery_OnlineFilter(t *testing.T) {
	on := true
	q, args := gcsControllerListQuery(domgcscontroller.ListFilter{Online: &on, Limit: 10, Offset: 0})
	if !strings.Contains(q, "pes.online = $") {
		t.Fatalf("online=true filter: %s", q)
	}
	if args[0] != true || args[1] != 10 || args[2] != 0 {
		t.Fatalf("args=%v", args)
	}

	off := false
	q, args = gcsControllerListQuery(domgcscontroller.ListFilter{Online: &off, Limit: 5, Offset: 0})
	if !strings.Contains(q, "COALESCE(pes.online, FALSE) = $") {
		t.Fatalf("online=false filter: %s", q)
	}
	if args[0] != false {
		t.Fatalf("args=%v", args)
	}
}

func TestGCSControllerListQuery_NoFilters(t *testing.T) {
	q, args := gcsControllerListQuery(domgcscontroller.ListFilter{Limit: 10, Offset: 0})
	if !strings.Contains(q, "WHERE gcs_controllers.deleted_at IS NULL") {
		t.Fatalf("soft-delete filter: %s", q)
	}
	if strings.Contains(q, "pes.online =") || strings.Contains(q, "COALESCE(pes.online, FALSE) =") {
		t.Fatalf("unexpected online filter: %s", q)
	}
	if args[0] != 10 || args[1] != 0 {
		t.Fatalf("args=%v", args)
	}
}
