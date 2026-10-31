package postgres

import (
	"strings"
	"testing"

	"mavlink-device-management-service/internal/domain/softwarepackage"
)

func TestSoftwarePackageListQuery_NewestFirstAndFilters(t *testing.T) {
	q, args := softwarePackageListQuery(softwarepackage.ListFilter{
		SoftwareType: softwarepackage.SoftwareTypeAgent,
		OSType:       softwarepackage.OSTypeLinux,
		Version:      "1.0.0",
		Status:       softwarepackage.StatusActive,
		Limit:        20,
		Offset:       40,
	})
	if !strings.Contains(q, "ORDER BY created_at DESC, id DESC") {
		t.Fatalf("order: %s", q)
	}
	if !strings.Contains(q, "software_type = $") || !strings.Contains(q, "os_type = $") {
		t.Fatalf("type filters: %s", q)
	}
	if !strings.Contains(q, "version = $") || !strings.Contains(q, "status = $") {
		t.Fatalf("version/status: %s", q)
	}
	if !strings.Contains(q, softwarePackageListColumns) || strings.Contains(q, "binary_data") {
		t.Fatalf("list must omit binary_data: %s", q)
	}
	for _, col := range []string{"description", "checksum", "original_filename"} {
		if strings.Contains(q, col) {
			t.Fatalf("list must omit %s: %s", col, q)
		}
	}
	if args[0] != "AGENT" || args[1] != "LINUX" || args[2] != "1.0.0" || args[3] != "ACTIVE" {
		t.Fatalf("filter args=%v", args[:4])
	}
	if args[4] != 20 || args[5] != 40 {
		t.Fatalf("limit/offset=%v", args[4:])
	}
}
