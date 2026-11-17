package connection

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	domconnection "mavlink-device-management-service/internal/domain/connection"
)

func TestConnectionListQuery_OrderAndJoins(t *testing.T) {
	q, args := connectionListQuery(domconnection.ListFilter{Limit: 20, Offset: 40})
	if !strings.Contains(q, "LEFT JOIN presence_endpoint_status dm_pes") {
		t.Fatalf("dm join: %s", q)
	}
	if !strings.Contains(q, "LEFT JOIN presence_endpoint_status gcs_pes") {
		t.Fatalf("gcs join: %s", q)
	}
	if !strings.Contains(q, "endpoint_type = 'dm_link'") || !strings.Contains(q, "endpoint_type = 'gcs_controller'") {
		t.Fatalf("endpoint types: %s", q)
	}
	if !strings.Contains(q, "ORDER BY "+connectionPresenceSortExpr+" ASC, c.created_at ASC, c.id ASC") {
		t.Fatalf("order: %s", q)
	}
	if strings.Contains(q, "WHERE ") {
		t.Fatalf("unexpected where: %s", q)
	}
	if args[0] != 20 || args[1] != 40 {
		t.Fatalf("args=%v", args)
	}
}

func TestConnectionListQuery_PresenceStatusFilter(t *testing.T) {
	q, args := connectionListQuery(domconnection.ListFilter{
		PresenceStatus: domconnection.PresenceStatusPartial,
		Limit:          10,
		Offset:         0,
	})
	if !strings.Contains(q, "WHERE "+connectionPresenceStatusExpr+" = $1") {
		t.Fatalf("filter: %s", q)
	}
	if args[0] != "partial" || args[1] != 10 || args[2] != 0 {
		t.Fatalf("args=%v", args)
	}
}

func TestConnectionListQuery_EndpointIDFilters(t *testing.T) {
	dm := uuid.MustParse("01900000-0000-7000-8000-0000000000b2")
	gcs := uuid.MustParse("01900000-0000-7000-8000-0000000000b3")
	q, args := connectionListQuery(domconnection.ListFilter{
		DMLinkID:        dm,
		GCSControllerID: gcs,
		PresenceStatus:  domconnection.PresenceStatusOnline,
		Limit:           5,
		Offset:          10,
	})
	if !strings.Contains(q, "WHERE c.dm_link_id = $1 AND c.gcs_controller_id = $2 AND "+connectionPresenceStatusExpr+" = $3") {
		t.Fatalf("filter: %s", q)
	}
	if args[0] != dm || args[1] != gcs || args[2] != "online" || args[3] != 5 || args[4] != 10 {
		t.Fatalf("args=%v", args)
	}
}
