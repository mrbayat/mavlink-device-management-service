package connection

import (
	"archive/zip"
	"bytes"
	"fmt"
)

const (
	folderDMLink        = "dm_link"
	folderGCSController = "gcs_controller"
	fileCA              = "ca.pem"
	fileClientCert      = "client.pem"
	fileClientKey       = "client.key"
)

type certBundle struct {
	caPEM     string
	clientPEM string
	clientKey string
}

func buildConnectionPackageZip(dmLink, gcsController certBundle, agentYAML, gcsConnectorYAML string) ([]byte, error) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	write := func(folder, name, content string) error {
		if content == "" {
			return fmt.Errorf("empty %s/%s", folder, name)
		}
		f, err := w.Create(folder + "/" + name)
		if err != nil {
			return err
		}
		_, err = f.Write([]byte(content))
		return err
	}
	for folder, bundle := range map[string]certBundle{
		folderDMLink:        dmLink,
		folderGCSController: gcsController,
	} {
		if err := write(folder, fileCA, bundle.caPEM); err != nil {
			_ = w.Close()
			return nil, err
		}
		if err := write(folder, fileClientCert, bundle.clientPEM); err != nil {
			_ = w.Close()
			return nil, err
		}
		if err := write(folder, fileClientKey, bundle.clientKey); err != nil {
			_ = w.Close()
			return nil, err
		}
	}
	if err := write(folderDMLink, fileAgentYAML, agentYAML); err != nil {
		_ = w.Close()
		return nil, err
	}
	if err := write(folderGCSController, fileConnectorYAML, gcsConnectorYAML); err != nil {
		_ = w.Close()
		return nil, err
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
