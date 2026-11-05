package connection

import (
	"fmt"
	"net"
	"path"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"

	domgcscontroller "mavlink-device-management-service/internal/domain/gcscontroller"
)

const fileConnectorYAML = "connector.yaml"

// GCSConnectorPaths is the Windows install layout and optional binary filename pattern for the package zip.
type GCSConnectorPaths struct {
	DataDir               string
	CAFile                string
	CertFile              string
	KeyFile               string
	BinaryFilenamePattern string
}

type gcsConnectorYAML struct {
	Router     string                     `yaml:"router"`
	ServerName string                     `yaml:"server_name"`
	CAFile     string                     `yaml:"ca_file"`
	CertFile   string                     `yaml:"cert_file"`
	KeyFile    string                     `yaml:"key_file"`
	ID         string                     `yaml:"id"`
	Device     string                     `yaml:"device"`
	Listen     string                     `yaml:"listen"`
	Identifier gcsConnectorYAMLIdentifier `yaml:"identifier"`
}

// Debug-only numeric identifiers; ignored by the GCS connector runtime.
type gcsConnectorYAMLIdentifier struct {
	GCS    int64 `yaml:"gcs"`
	DMLink int64 `yaml:"dm_link"`
}

func buildGCSConnectorYAML(
	paths GCSConnectorPaths,
	routerAddress, routerPort string,
	dmLinkID uuid.UUID,
	dmLinkIdentifierID int64,
	gcs domgcscontroller.Controller,
) (string, error) {
	dataDir := strings.TrimRight(strings.TrimSpace(paths.DataDir), `/\`)
	caFile := strings.TrimSpace(paths.CAFile)
	certFile := strings.TrimSpace(paths.CertFile)
	keyFile := strings.TrimSpace(paths.KeyFile)
	addr := strings.TrimSpace(routerAddress)
	port := strings.TrimSpace(routerPort)
	if dataDir == "" || caFile == "" || certFile == "" || keyFile == "" || addr == "" || port == "" {
		return "", fmt.Errorf("gcs connector yaml inputs incomplete")
	}
	if dmLinkID == uuid.Nil || gcs.ID == uuid.Nil {
		return "", fmt.Errorf("gcs connector yaml ids incomplete")
	}
	listen := net.JoinHostPort(strings.TrimSpace(gcs.IP), strconv.Itoa(gcs.Port))
	if _, _, err := net.SplitHostPort(listen); err != nil {
		return "", fmt.Errorf("gcs listen: %w", err)
	}
	router := net.JoinHostPort(addr, port)
	idDir := strconv.FormatInt(gcs.IdentifierID, 10)
	doc := gcsConnectorYAML{
		Router:     router,
		ServerName: addr,
		CAFile:     windowsCertPath(dataDir, idDir, caFile),
		CertFile:   windowsCertPath(dataDir, idDir, certFile),
		KeyFile:    windowsCertPath(dataDir, idDir, keyFile),
		ID:         gcs.ID.String(),
		Device:     dmLinkID.String(),
		Listen:     listen,
		Identifier: gcsConnectorYAMLIdentifier{
			GCS:    gcs.IdentifierID,
			DMLink: dmLinkIdentifierID,
		},
	}
	raw, err := yaml.Marshal(&doc)
	if err != nil {
		return "", err
	}
	out := string(raw)
	if out == "" {
		return "", fmt.Errorf("empty gcs connector yaml")
	}
	return out, nil
}

func windowsCertPath(dataDir, identifierID, fileName string) string {
	return dataDir + `\` + identifierID + `\certs\` + path.Base(strings.ReplaceAll(fileName, `\`, "/"))
}
