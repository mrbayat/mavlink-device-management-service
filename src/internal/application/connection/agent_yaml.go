package connection

import (
	"fmt"
	"net"
	"strings"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"

	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
)

const fileAgentYAML = "agent.yaml"

// AgentPaths is the Linux cert layout, package serial defaults from dm_links.package_serial, and binary name pattern.
// Mode/Device/Baud come only from Management YAML config (placeholder until install.sh
// rewrites device on Install and again on Restart).
type AgentPaths struct {
	CAFile                string
	CertFile              string
	KeyFile               string
	BinaryFilenamePattern string
	Mode                  string
	Device                string
	Baud                  int
}

type agentYAML struct {
	Router     string        `yaml:"router"`
	ServerName string        `yaml:"server_name"`
	CAFile     string        `yaml:"ca_file"`
	CertFile   string        `yaml:"cert_file"`
	KeyFile    string        `yaml:"key_file"`
	ID         string        `yaml:"id"`
	Link       agentYAMLLink `yaml:"link"`
	Identifier int64         `yaml:"identifier"`
}

type agentYAMLLink struct {
	Mode   string `yaml:"mode"`
	Device string `yaml:"device"`
	Baud   int    `yaml:"baud"`
}

func buildAgentYAML(
	paths AgentPaths,
	routerAddress, routerPort string,
	dmLink domdmlink.Link,
) (string, error) {
	caFile := strings.TrimSpace(paths.CAFile)
	certFile := strings.TrimSpace(paths.CertFile)
	keyFile := strings.TrimSpace(paths.KeyFile)
	addr := strings.TrimSpace(routerAddress)
	port := strings.TrimSpace(routerPort)
	if caFile == "" || certFile == "" || keyFile == "" || addr == "" || port == "" {
		return "", fmt.Errorf("agent yaml inputs incomplete")
	}
	if dmLink.ID == uuid.Nil {
		return "", fmt.Errorf("agent yaml id incomplete")
	}
	mode := strings.TrimSpace(paths.Mode)
	device := strings.TrimSpace(paths.Device)
	baud := paths.Baud
	if mode == "" || device == "" || baud < 1 {
		return "", fmt.Errorf("agent yaml link incomplete")
	}
	router := net.JoinHostPort(addr, port)
	doc := agentYAML{
		Router:     router,
		ServerName: addr,
		CAFile:     caFile,
		CertFile:   certFile,
		KeyFile:    keyFile,
		ID:         dmLink.ID.String(),
		Link: agentYAMLLink{
			Mode:   mode,
			Device: device,
			Baud:   baud,
		},
		Identifier: dmLink.IdentifierID,
	}
	raw, err := yaml.Marshal(&doc)
	if err != nil {
		return "", err
	}
	out := string(raw)
	if out == "" {
		return "", fmt.Errorf("empty agent yaml")
	}
	return out, nil
}
