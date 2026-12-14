package connection

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io/fs"
	"strings"
)

const (
	folderDMLink            = "dm_link"
	folderGCSController     = "gcs_controller"
	fileCA                  = "ca.pem"
	fileClientCert          = "client.pem"
	fileClientKey           = "client.key"
	fileChecksumSHA256      = "checksum.sha256"
	fileDMLinkInstallScript = "install.sh"
	fileGCSInstallScript    = "install.ps1"
	fileGCSInstallLauncher  = "install.cmd"
	fileReadme              = "README.txt"
)

type certBundle struct {
	caPEM     string
	clientPEM string
	clientKey string
}

// packageBinaryFile is optional software bytes + checksum under a package folder.
// Empty filename, data, or checksum skips both files.
type packageBinaryFile struct {
	filename string
	data     []byte
	checksum string
}

func (b packageBinaryFile) present() bool {
	return strings.TrimSpace(b.filename) != "" && len(b.data) > 0 && strings.TrimSpace(b.checksum) != ""
}

// packageContents is everything that goes into one connection package zip.
// The video YAMLs are optional: empty means the package has no video config.
type packageContents struct {
	dmLink, gcsController           certBundle
	agentYAML, gcsConnectorYAML     string
	agentVideoYAML, gcsVideoYAML    string
	agentBinary, gcsConnectorBinary packageBinaryFile
}

func buildConnectionPackageZip(c packageContents) ([]byte, error) {
	dmLink, gcsController := c.dmLink, c.gcsController
	agentYAML, gcsConnectorYAML := c.agentYAML, c.gcsConnectorYAML
	agentBinary, gcsBinary := c.agentBinary, c.gcsConnectorBinary
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	fail := func(err error) ([]byte, error) {
		_ = w.Close()
		return nil, err
	}
	writeFile := func(folder, name string, data []byte, mode fs.FileMode) error {
		h := &zip.FileHeader{
			Name:   folder + "/" + name,
			Method: zip.Deflate,
		}
		h.SetMode(mode)
		f, err := w.CreateHeader(h)
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		return err
	}
	const (
		modeFile = 0o644
		modeExec = 0o755
	)
	writeBytes := func(folder, name string, data []byte) error {
		return writeFile(folder, name, data, modeFile)
	}
	writeText := func(folder, name, content string) error {
		if content == "" {
			return fmt.Errorf("empty %s/%s", folder, name)
		}
		return writeBytes(folder, name, []byte(content))
	}
	writeOptionalBinary := func(folder string, binary packageBinaryFile) error {
		if !binary.present() {
			return nil
		}
		if err := writeBytes(folder, strings.TrimSpace(binary.filename), binary.data); err != nil {
			return err
		}
		return writeBytes(folder, fileChecksumSHA256, []byte(strings.TrimSpace(binary.checksum)))
	}
	writeInstallAsset := func(folder, name string, data []byte, mode fs.FileMode) error {
		if len(bytes.TrimSpace(data)) == 0 {
			return fmt.Errorf("empty %s/%s asset", folder, name)
		}
		return writeFile(folder, name, data, mode)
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
	for _, optional := range []struct {
		folder, name, content string
	}{
		{folderDMLink, fileAgentVideoYAML, c.agentVideoYAML},
		{folderGCSController, fileConnectorVideoYAML, c.gcsVideoYAML},
	} {
		if optional.content == "" {
			continue
		}
		if err := writeBytes(optional.folder, optional.name, []byte(optional.content)); err != nil {
			return fail(err)
		}
	}
	for _, asset := range []struct {
		folder, name string
		data         []byte
		mode         fs.FileMode
	}{
		{folderDMLink, fileDMLinkInstallScript, dmLinkInstallScript, modeExec},
		{folderDMLink, fileReadme, dmLinkReadme, modeFile},
		{folderGCSController, fileGCSInstallScript, gcsInstallScript, modeFile},
		{folderGCSController, fileGCSInstallLauncher, gcsInstallLauncher, modeFile},
		{folderGCSController, fileReadme, gcsReadme, modeFile},
	} {
		if err := writeInstallAsset(asset.folder, asset.name, asset.data, asset.mode); err != nil {
			return fail(err)
		}
	}
	for _, entry := range []struct {
		folder string
		binary packageBinaryFile
	}{
		{folderDMLink, agentBinary},
		{folderGCSController, gcsBinary},
	} {
		if err := writeOptionalBinary(entry.folder, entry.binary); err != nil {
			return fail(err)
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

func packageBinaryFilename(pattern, version, fileFormat string) string {
	base := strings.ReplaceAll(strings.TrimSpace(pattern), "{version}", strings.TrimSpace(version))
	format := strings.TrimSpace(fileFormat)
	if base == "" || format == "" {
		return base
	}
	return base + "." + format
}
