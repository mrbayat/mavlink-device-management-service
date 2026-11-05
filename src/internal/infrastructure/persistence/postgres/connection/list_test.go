package connection

import (
	"strings"
	"testing"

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
	if strings.Contains(q, "WHERE "+connectionPresenceStatusExpr) {
		t.Fatalf("unexpected presence filter: %s", q)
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
