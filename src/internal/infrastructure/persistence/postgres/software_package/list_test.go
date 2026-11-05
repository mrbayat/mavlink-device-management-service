package softwarepackage

import (
	"strings"
	"testing"

	domsoftwarepackage "mavlink-device-management-service/internal/domain/softwarepackage"
)

func TestSoftwarePackageListQuery_NewestFirstAndFilters(t *testing.T) {
	q, args := softwarePackageListQuery(domsoftwarepackage.ListFilter{
		SoftwareType: domsoftwarepackage.SoftwareTypeDMLink,
		OSType:       domsoftwarepackage.OSTypeLinux,
		Version:      "1.0.0",
		Status:       domsoftwarepackage.StatusActive,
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
	if args[0] != "DMLINK" || args[1] != "LINUX" || args[2] != "1.0.0" || args[3] != "ACTIVE" {
		t.Fatalf("filter args=%v", args[:4])
	}
	if args[4] != 20 || args[5] != 40 {
		t.Fatalf("limit/offset=%v", args[4:])
	}
}

func TestSoftwarePackageListQuery_IsLatestFilter(t *testing.T) {
	latest := true
	q, args := softwarePackageListQuery(domsoftwarepackage.ListFilter{
		IsLatest: &latest,
		Limit:    10,
		Offset:   0,
	})
	if !strings.Contains(q, "is_latest = $") {
		t.Fatalf("is_latest filter missing: %s", q)
	}
	if args[0] != true || args[1] != 10 || args[2] != 0 {
		t.Fatalf("args=%v", args)
	}
}
