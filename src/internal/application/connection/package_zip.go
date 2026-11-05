package connection

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
)

const (
	folderDMLink        = "dm_link"
	folderGCSController = "gcs_controller"
	fileCA              = "ca.pem"
	fileClientCert      = "client.pem"
	fileClientKey       = "client.key"
	fileChecksumSHA256  = "checksum.sha256"
)

type certBundle struct {
	caPEM     string
	clientPEM string
	clientKey string
}

// agentBinaryFile is optional agent bytes + checksum under dm_link/. Empty filename, data, or checksum skips both.
type agentBinaryFile struct {
	filename string
	data     []byte
	checksum string
}

func (b agentBinaryFile) present() bool {
	return strings.TrimSpace(b.filename) != "" && len(b.data) > 0 && strings.TrimSpace(b.checksum) != ""
}

func buildConnectionPackageZip(
	dmLink, gcsController certBundle,
	agentYAML, gcsConnectorYAML string,
	agentBinary agentBinaryFile,
) ([]byte, error) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	fail := func(err error) ([]byte, error) {
		_ = w.Close()
		return nil, err
	}
	writeBytes := func(folder, name string, data []byte) error {
		f, err := w.Create(folder + "/" + name)
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		return err
	}
	writeText := func(folder, name, content string) error {
		if content == "" {
			return fmt.Errorf("empty %s/%s", folder, name)
		}
		return writeBytes(folder, name, []byte(content))
	}
	for _, entry := range []struct {
		folder string
		bundle certBundle
	}{
		{folderDMLink, dmLink},
		{folderGCSController, gcsController},
	} {
		for _, file := range []struct {
			name, content string
		}{
			{fileCA, entry.bundle.caPEM},
			{fileClientCert, entry.bundle.clientPEM},
			{fileClientKey, entry.bundle.clientKey},
		} {
			if err := writeText(entry.folder, file.name, file.content); err != nil {
				return fail(err)
			}
		}
	}
	if err := writeText(folderDMLink, fileAgentYAML, agentYAML); err != nil {
		return fail(err)
	}
	if err := writeText(folderGCSController, fileConnectorYAML, gcsConnectorYAML); err != nil {
		return fail(err)
	}
	if agentBinary.present() {
		for _, file := range []struct {
			name string
			data []byte
		}{
			{strings.TrimSpace(agentBinary.filename), agentBinary.data},
			{fileChecksumSHA256, []byte(strings.TrimSpace(agentBinary.checksum))},
		} {
			if err := writeBytes(folderDMLink, file.name, file.data); err != nil {
				return fail(err)
			}
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	out := buf.Bytes()
	if len(out) == 0 {
		return nil, fmt.Errorf("empty zip")
	}
	return out, nil
}

func agentBinaryFilename(pattern, version, fileFormat string) string {
	base := strings.ReplaceAll(strings.TrimSpace(pattern), "{version}", strings.TrimSpace(version))
	format := strings.TrimSpace(fileFormat)
	if base == "" || format == "" {
		return base
	}
	return base + "." + format
}
