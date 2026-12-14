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

func TestValidate_VideoBitrate(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		bitrate int
		ok      bool
	}{
		{0, true},
		{videoMinBitrateBPS, true},
		{2_000_000, true},
		{videoMaxBitrateBPS, true},
		{videoMinBitrateBPS - 1, false},
		{videoMaxBitrateBPS + 1, false},
		{-1, false},
	} {
		cfg := minimalValidConfig()
		cfg.ConnectionPackages.Video = VideoPackageConfig{
			Enabled: true, SRTPort: 8890, TokenPort: 8443, WHEPPort: 8889, BitrateBPS: tc.bitrate,
		}
		err := cfg.Validate("local")
		if tc.ok && err != nil {
			t.Fatalf("bitrate %d: %v", tc.bitrate, err)
		}
		if !tc.ok && (err == nil || !strings.Contains(err.Error(), "connection_packages.video.bitrate_bps")) {
			t.Fatalf("bitrate %d: err=%v", tc.bitrate, err)
		}
	}
}
