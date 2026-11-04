package connection

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	domgcscontroller "mavlink-device-management-service/internal/domain/gcscontroller"
)

func TestBuildGCSConnectorYAML(t *testing.T) {
	t.Parallel()
	dmLinkID := uuid.MustParse("01900000-0000-7000-8000-0000000000b2")
	gcsID := uuid.MustParse("01900000-0000-7000-8000-0000000000b3")
	got, err := buildGCSConnectorYAML(
		GCSConnectorPaths{
			DataDir:  `C:\ProgramData\mavlink-device-gcs-connector`,
			CAFile:   "ca.pem",
			CertFile: "client.pem",
			KeyFile:  "client.key",
		},
		"mavlink.router.local",
		"8086",
		dmLinkID,
		1000,
		domgcscontroller.Controller{
			ID: gcsID, IdentifierID: 1001, IP: "127.0.0.1", Port: 5760,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"router: mavlink.router.local:8086\n",
		"server_name: mavlink.router.local\n",
		"id: " + gcsID.String() + "\n",
		"device: " + dmLinkID.String() + "\n",
		"listen: 127.0.0.1:5760\n",
		"identifier:\n",
		"gcs: 1001\n",
		"dm_link: 1000\n",
		`ca_file: C:\ProgramData\mavlink-device-gcs-connector\1001\certs\ca.pem`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}
