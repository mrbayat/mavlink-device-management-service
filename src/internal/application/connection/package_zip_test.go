package connection

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
)

func TestBuildConnectionPackageZip_AlwaysIncludesInstallScripts(t *testing.T) {
	t.Parallel()
	raw := mustBuildPackageZip(t, packageBinaryFile{}, packageBinaryFile{})
	assertInstallScripts(t, raw)
}

func TestBuildConnectionPackageZip_OptionalBinaries(t *testing.T) {
	t.Parallel()
	const (
		agentName   = "mavlink-device-agent-1.2.3"
		gcsName     = "mavlink-device-gcs-connector-2.0.0"
		checksum    = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		gcsChecksum = "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"
	)

	cases := []struct {
		name      string
		agent     packageBinaryFile
		gcs       packageBinaryFile
		wantAgent bool
		wantGCS   bool
	}{
		{
			name:      "both_included",
			agent:     packageBinaryFile{filename: agentName, data: []byte{1, 2, 3}, checksum: checksum},
			gcs:       packageBinaryFile{filename: gcsName, data: []byte{4, 5}, checksum: gcsChecksum},
			wantAgent: true,
			wantGCS:   true,
		},
		{
			name:      "agent_only",
			agent:     packageBinaryFile{filename: agentName, data: []byte{1, 2, 3}, checksum: checksum},
			wantAgent: true,
		},
		{
			name:    "gcs_only",
			gcs:     packageBinaryFile{filename: gcsName, data: []byte{4, 5}, checksum: gcsChecksum},
			wantGCS: true,
		},
		{name: "empty"},
		{name: "agent_missing_checksum", agent: packageBinaryFile{filename: agentName, data: []byte{1}, checksum: ""}},
		{name: "gcs_missing_data", gcs: packageBinaryFile{filename: gcsName, checksum: gcsChecksum}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			raw := mustBuildPackageZip(t, tc.agent, tc.gcs)
			assertInstallScripts(t, raw)
			got := readZip(t, raw)
			assertOptionalBinary(t, got, folderDMLink, agentName, checksum, tc.agent.data, tc.wantAgent)
			assertOptionalBinary(t, got, folderGCSController, gcsName, gcsChecksum, tc.gcs.data, tc.wantGCS)
		})
	}
}

func TestPackageBinaryFilename(t *testing.T) {
	t.Parallel()
	if got := packageBinaryFilename("mavlink-device-agent-{version}", "1.2.3", "zip"); got != "mavlink-device-agent-1.2.3.zip" {
		t.Fatalf("agent got=%q", got)
	}
	if got := packageBinaryFilename("mavlink-device-gcs-connector-{version}", "2.0.0", "zip"); got != "mavlink-device-gcs-connector-2.0.0.zip" {
		t.Fatalf("gcs got=%q", got)
	}
}

func assertOptionalBinary(t *testing.T, got map[string][]byte, folder, name, checksum string, data []byte, want bool) {
	t.Helper()
	binaryPath := folder + "/" + name
	checksumPath := folder + "/" + fileChecksumSHA256
	_, hasBinary := got[binaryPath]
	_, hasChecksum := got[checksumPath]
	if !want {
		if hasBinary || hasChecksum {
			t.Fatalf("unexpected %s files: binary=%v checksum=%v", folder, hasBinary, hasChecksum)
		}
		return
	}
	if string(got[binaryPath]) != string(data) {
		t.Fatalf("%s binary=%v", folder, got[binaryPath])
	}
	if string(got[checksumPath]) != checksum {
		t.Fatalf("%s checksum=%q", folder, got[checksumPath])
	}
}

func mustBuildPackageZip(t *testing.T, agent, gcs packageBinaryFile) []byte {
	t.Helper()
	dm := certBundle{caPEM: "ca", clientPEM: "c", clientKey: "k"}
	gcsCerts := certBundle{caPEM: "ca", clientPEM: "gc", clientKey: "gk"}
	raw, err := buildConnectionPackageZip(dm, gcsCerts, "agent: true\n", "connector: true\n", agent, gcs)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func assertInstallScripts(t *testing.T, raw []byte) {
	t.Helper()
	files := map[string]*zip.File{}
	for _, f := range zipReader(t, raw).File {
		files[f.Name] = f
	}
	if _, ok := files[folderGCSController+"/"+fileDMLinkInstallScript]; ok {
		t.Fatal("gcs_controller must not include install.sh")
	}
	assertInstallScript(t, files, folderDMLink+"/"+fileDMLinkInstallScript, "mavlink-device-agent", true)
	assertDMLinkInstallSerialDetect(t, files)
	assertInstallScript(t, files, folderGCSController+"/"+fileGCSInstallScript, "mavlink-device-gcs-connector", false)
	assertInstallScript(t, files, folderGCSController+"/"+fileGCSUninstallScript, "mavlink-device-gcs-connector", false)
}

func assertDMLinkInstallSerialDetect(t *testing.T, files map[string]*zip.File) {
	t.Helper()
	path := folderDMLink + "/" + fileDMLinkInstallScript
	f := files[path]
	if f == nil {
		t.Fatalf("missing %s", path)
	}
	body := readZipEntry(t, f)
	for _, want := range []string{
		"ttyACM",
		"ttyUSB",
		"serial configured",
		"resolve_serial_and_rewrite_agent_yaml",
		`resolve_serial_and_rewrite_agent_yaml "${CONFIG_PATH}"`,
		"INSTALL_TMPDIR",
		"cleanup_install_tmp",
	} {
		if !bytes.Contains(body, []byte(want)) {
			t.Fatalf("%s missing serial-detect marker %q", path, want)
		}
	}
}

func assertInstallScript(t *testing.T, files map[string]*zip.File, path, serviceMarker string, wantExec bool) {
	t.Helper()
	f := files[path]
	if f == nil {
		t.Fatalf("missing %s", path)
	}
	body := readZipEntry(t, f)
	if len(bytes.TrimSpace(body)) == 0 {
		t.Fatalf("empty %s", path)
	}
	if !bytes.Contains(body, []byte(serviceMarker)) {
		t.Fatalf("%s missing %q", path, serviceMarker)
	}
	if wantExec && f.Mode()&0o111 == 0 {
		t.Fatalf("%s mode=%v want executable", path, f.Mode())
	}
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
