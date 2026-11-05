package config

import (
	"strings"
	"testing"
)

func TestValidate_AgentBinaryFilenamePatternRequired(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.ConnectionPackages.Agent.BinaryFilenamePattern = ""
	err := cfg.Validate("local")
	if err == nil || !strings.Contains(err.Error(), "connection_packages.agent.binary_filename_pattern") {
		t.Fatalf("err=%v", err)
	}
}

func TestValidate_AgentBinaryFilenamePatternNeedsVersion(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.ConnectionPackages.Agent.BinaryFilenamePattern = "mavlink-device-agent"
	err := cfg.Validate("local")
	if err == nil || !strings.Contains(err.Error(), "must contain {version}") {
		t.Fatalf("err=%v", err)
	}
}

func TestValidate_GCSConnectorBinaryFilenamePatternRequired(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.ConnectionPackages.GCSConnector.BinaryFilenamePattern = ""
	err := cfg.Validate("local")
	if err == nil || !strings.Contains(err.Error(), "connection_packages.gcs_connector.binary_filename_pattern") {
		t.Fatalf("err=%v", err)
	}
}

func TestValidate_GCSConnectorBinaryFilenamePatternNeedsVersion(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.ConnectionPackages.GCSConnector.BinaryFilenamePattern = "mavlink-device-gcs-connector"
	err := cfg.Validate("local")
	if err == nil || !strings.Contains(err.Error(), "must contain {version}") {
		t.Fatalf("err=%v", err)
	}
}
