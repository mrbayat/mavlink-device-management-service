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
	const checksum = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	agentPath := folderDMLink + "/" + agentName
	checksumPath := folderDMLink + "/" + fileChecksumSHA256

	cases := []struct {
		name    string
		agent   agentBinaryFile
		include bool
	}{
		{
			name:    "included",
			agent:   agentBinaryFile{filename: agentName, data: []byte{1, 2, 3}, checksum: checksum},
			include: true,
		},
		{name: "empty", agent: agentBinaryFile{}},
		{name: "missing_checksum", agent: agentBinaryFile{filename: agentName, data: []byte{1}, checksum: ""}},
		{name: "missing_data", agent: agentBinaryFile{filename: agentName, checksum: checksum}},
		{name: "missing_filename", agent: agentBinaryFile{data: []byte{1}, checksum: checksum}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			raw, err := buildConnectionPackageZip(dm, gcs, "agent: true\n", "connector: true\n", tc.agent)
			if err != nil {
				t.Fatal(err)
			}
			got := readZip(t, raw)
			_, hasBinary := got[agentPath]
			_, hasChecksum := got[checksumPath]
			if !tc.include {
				if hasBinary || hasChecksum {
					t.Fatalf("unexpected agent files: binary=%v checksum=%v", hasBinary, hasChecksum)
				}
				return
			}
			if string(got[agentPath]) != string(tc.agent.data) {
				t.Fatalf("binary=%v", got[agentPath])
			}
			if string(got[checksumPath]) != checksum {
				t.Fatalf("checksum=%q", got[checksumPath])
			}
		})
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
