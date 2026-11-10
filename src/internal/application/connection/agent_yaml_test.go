package connection

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
)

func TestBuildAgentYAML(t *testing.T) {
	t.Parallel()
	dmLinkID := uuid.MustParse("01900000-0000-7000-8000-0000000000b2")
	got, err := buildAgentYAML(
		AgentPaths{
			CAFile:   "/etc/mavlink-device-agent/certs/ca.pem",
			CertFile: "/etc/mavlink-device-agent/certs/client.pem",
			KeyFile:  "/etc/mavlink-device-agent/certs/client.key",
			Baud:     115200,
		},
		"mavlink.router.local",
		"8086",
		domdmlink.Link{
			ID:           dmLinkID,
			IdentifierID: 1000,
			ClientLink:   domdmlink.ClientLink{Mode: "serial", Device: "/dev/ttyACM0"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"router: mavlink.router.local:8086\n",
		"server_name: mavlink.router.local\n",
		"ca_file: /etc/mavlink-device-agent/certs/ca.pem\n",
		"id: " + dmLinkID.String() + "\n",
		"mode: serial\n",
		"device: /dev/ttyACM0\n",
		"baud: 115200\n",
		"identifier: 1000\n",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}
