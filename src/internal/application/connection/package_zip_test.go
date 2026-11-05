package connection

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
)

func TestBuildConnectionPackageZip_AlwaysIncludesInstallScript(t *testing.T) {
	t.Parallel()
	raw := mustBuildPackageZip(t, agentBinaryFile{})
	assertInstallScript(t, raw)
}

func TestBuildConnectionPackageZip_OptionalAgentBinary(t *testing.T) {
	t.Parallel()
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
			raw := mustBuildPackageZip(t, tc.agent)
			assertInstallScript(t, raw)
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

func mustBuildPackageZip(t *testing.T, agent agentBinaryFile) []byte {
	t.Helper()
	dm := certBundle{caPEM: "ca", clientPEM: "c", clientKey: "k"}
	gcs := certBundle{caPEM: "ca", clientPEM: "gc", clientKey: "gk"}
	raw, err := buildConnectionPackageZip(dm, gcs, "agent: true\n", "connector: true\n", agent)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func assertInstallScript(t *testing.T, raw []byte) {
	t.Helper()
	path := folderDMLink + "/" + fileInstallScript
	for _, f := range zipReader(t, raw).File {
		if f.Name != path {
			continue
		}
		body := readZipEntry(t, f)
		if len(bytes.TrimSpace(body)) == 0 {
			t.Fatal("empty install.sh")
		}
		if !bytes.Contains(body, []byte("mavlink-device-agent")) {
			t.Fatal("install.sh missing service name")
		}
		if f.Mode()&0o111 == 0 {
			t.Fatalf("install.sh mode=%v want executable", f.Mode())
		}
		return
	}
	t.Fatalf("missing %s", path)
}

func zipReader(t *testing.T, raw []byte) *zip.Reader {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	return zr
}

func readZipEntry(t *testing.T, f *zip.File) []byte {
	t.Helper()
	rc, err := f.Open()
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func readZip(t *testing.T, raw []byte) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	for _, f := range zipReader(t, raw).File {
		out[f.Name] = readZipEntry(t, f)
	}
	return out
}
