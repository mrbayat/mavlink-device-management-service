package connection

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
)

func TestBuildConnectionPackageZip_OptionalAgentBinary(t *testing.T) {
	t.Parallel()
	dm := certBundle{caPEM: "ca", clientPEM: "c", clientKey: "k"}
	gcs := certBundle{caPEM: "ca", clientPEM: "gc", clientKey: "gk"}
	const agentName = "mavlink-device-agent-1.2.3"
	raw, err := buildConnectionPackageZip(dm, gcs, "agent: true\n", "connector: true\n", agentBinaryFile{
		filename: agentName,
		data:     []byte{1, 2, 3},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := readZip(t, raw)
	if string(got["dm_link/"+agentName]) != "\x01\x02\x03" {
		t.Fatalf("binary=%v", got["dm_link/"+agentName])
	}

	raw, err = buildConnectionPackageZip(dm, gcs, "agent: true\n", "connector: true\n", agentBinaryFile{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := readZip(t, raw)["dm_link/"+agentName]; ok {
		t.Fatal("unexpected agent binary")
	}
}

func TestAgentBinaryFilename(t *testing.T) {
	t.Parallel()
	if got := agentBinaryFilename("mavlink-device-agent-{version}", "1.2.3", "zip"); got != "mavlink-device-agent-1.2.3.zip" {
		t.Fatalf("got=%q", got)
	}
}

func readZip(t *testing.T, raw []byte) map[string][]byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		out[f.Name] = body
	}
	return out
}
