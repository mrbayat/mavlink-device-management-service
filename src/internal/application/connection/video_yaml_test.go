package connection

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

var (
	videoTestLink = uuid.MustParse("01a241b2-5196-78ee-a02a-fb8fc5f77198")
	videoTestEP   = VideoEndpoints{Enabled: true, SRTPort: 8890, TokenPort: 8443, WHEPPort: 8889}
	videoAgentP   = AgentPaths{
		CAFile:   "/etc/mavlink-device-agent/certs/ca.pem",
		CertFile: "/etc/mavlink-device-agent/certs/client.pem",
		KeyFile:  "/etc/mavlink-device-agent/certs/client.key",
	}
	videoGCSP = GCSConnectorPaths{
		DataDir:  `C:\ProgramData\mavlink-device-gcs-connector`,
		CAFile:   "ca.pem",
		CertFile: "client.pem",
		KeyFile:  "client.key",
	}
)

// The exact text matters: it is parsed by the agent and connector video
// loaders (the connector's is strict about unknown keys) and these are the
// values tuned on real devices. Fixture copies of these goldens are loaded by
// tests in mavlink-device-agent-service and mavlink-device-gcs-connector-service.
const wantAgentVideoYAML = `video:
    enabled: true
    camera:
        device: auto
        width: 1280
        height: 720
        fps: 30
    encoder:
        bitrate_bps: 2000000
        gop: 20
        adaptive: false
    srt:
        address: mavlink.router.oracium.ir:8890
        streamid: publish:dm/01a241b2-5196-78ee-a02a-fb8fc5f77198/cam0
        latency_ms: 400
        peer_idle_timeout: 5s
        passphrase: ""
        queue_ms: 500
    auth:
        mode: token
        token_url: https://mavlink.router.oracium.ir:8443/v1/token
        server_name: mavlink.router.oracium.ir
        ca_file: /etc/mavlink-device-agent/certs/ca.pem
        cert_file: /etc/mavlink-device-agent/certs/client.pem
        key_file: /etc/mavlink-device-agent/certs/client.key
        timeout: 5s
    stall_timeout: 3s
    startup_timeout: 10s
    status_interval: 10s
`

const wantConnectorVideoYAML = `video:
    enabled: true
    whep_base_url: https://mavlink.router.oracium.ir:8889
    path: dm/01a241b2-5196-78ee-a02a-fb8fc5f77198/cam0
    auth:
        mode: token
        token_url: https://mavlink.router.oracium.ir:8443/v1/token
        server_name: mavlink.router.oracium.ir
        ca_file: C:\ProgramData\mavlink-device-gcs-connector\1000\certs\ca.pem
        cert_file: C:\ProgramData\mavlink-device-gcs-connector\1000\certs\client.pem
        key_file: C:\ProgramData\mavlink-device-gcs-connector\1000\certs\client.key
        timeout: 5s
    output:
        host: 127.0.0.1
        port: 5600
        payload_type: 96
        reorder_window: 300ms
        reorder_max_packets: 512
    no_media_timeout: 3s
    status_interval: 10s
`

func TestBuildAgentVideoYAML_Golden(t *testing.T) {
	t.Parallel()
	got, err := buildAgentVideoYAML(videoTestEP, "mavlink.router.oracium.ir", videoAgentP, videoTestLink)
	if err != nil {
		t.Fatal(err)
	}
	if got != wantAgentVideoYAML {
		t.Fatalf("agent video.yaml changed:\n%s", got)
	}
}

func TestBuildGCSConnectorVideoYAML_Golden(t *testing.T) {
	t.Parallel()
	got, err := buildGCSConnectorVideoYAML(videoTestEP, "mavlink.router.oracium.ir", videoGCSP, videoTestLink, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if got != wantConnectorVideoYAML {
		t.Fatalf("connector-video.yaml changed:\n%s", got)
	}
}

// The agent publishes the path and the ground station reads it. If the two
// files ever disagree there is no picture and no error on either side.
func TestBuildAgentVideoYAML_Bitrate(t *testing.T) {
	for _, tc := range []struct {
		configured int
		want       string // "" = rejected
	}{
		{0, "bitrate_bps: 2000000"},
		{1_000_000, "bitrate_bps: 1000000"},
		{VideoMinBitrateBPS, "bitrate_bps: 250000"},
		{VideoMaxBitrateBPS, "bitrate_bps: 8000000"},
		{VideoMinBitrateBPS - 1, ""},
		{VideoMaxBitrateBPS + 1, ""},
		{-5, ""},
	} {
		ep := videoTestEP
		ep.BitrateBPS = tc.configured
		got, err := buildAgentVideoYAML(ep, "mavlink.router.oracium.ir", videoAgentP, videoTestLink)
		if tc.want == "" {
			if err == nil {
				t.Fatalf("bitrate %d accepted", tc.configured)
			}
			continue
		}
		if err != nil {
			t.Fatalf("bitrate %d: %v", tc.configured, err)
		}
		if !strings.Contains(got, tc.want+"\n") {
			t.Fatalf("bitrate %d: want %q in:\n%s", tc.configured, tc.want, got)
		}
	}
}

func TestBuildAgentVideoYAML_AdaptiveBitrate(t *testing.T) {
	for _, tc := range []struct {
		bitrate int
		want    string
	}{
		{0, "bitrate_bps: 2000000\n        gop: 20\n        adaptive: true\n        min_bitrate_bps: 300000\n"},
		// A target below the usual floor leaves nothing to adapt.
		{VideoMinBitrateBPS, "bitrate_bps: 250000\n        gop: 20\n        adaptive: true\n        min_bitrate_bps: 250000\n"},
	} {
		ep := videoTestEP
		ep.BitrateBPS, ep.AdaptiveBitrate = tc.bitrate, true
		got, err := buildAgentVideoYAML(ep, "mavlink.router.oracium.ir", videoAgentP, videoTestLink)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, tc.want) {
			t.Fatalf("bitrate %d: want %q in:\n%s", tc.bitrate, tc.want, got)
		}
	}
}

func TestVideoYAMLs_AgreeOnStreamPath(t *testing.T) {
	t.Parallel()
	agent, err := buildAgentVideoYAML(videoTestEP, "r.example", videoAgentP, videoTestLink)
	if err != nil {
		t.Fatal(err)
	}
	gcs, err := buildGCSConnectorVideoYAML(videoTestEP, "r.example", videoGCSP, videoTestLink, 7)
	if err != nil {
		t.Fatal(err)
	}
	path := "dm/" + videoTestLink.String() + "/cam0"
	if !strings.Contains(agent, "streamid: publish:"+path+"\n") || !strings.Contains(gcs, "path: "+path+"\n") {
		t.Fatalf("paths differ:\n%s\n%s", agent, gcs)
	}
}

func TestVideoYAMLs_ExplicitHostOverridesRouterAddress(t *testing.T) {
	t.Parallel()
	ep := videoTestEP
	ep.Host = "video.example"
	agent, err := buildAgentVideoYAML(ep, "router.example", videoAgentP, videoTestLink)
	if err != nil {
		t.Fatal(err)
	}
	gcs, err := buildGCSConnectorVideoYAML(ep, "router.example", videoGCSP, videoTestLink, 7)
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range []string{agent, gcs} {
		if strings.Contains(doc, "router.example") || !strings.Contains(doc, "server_name: video.example\n") {
			t.Fatalf("host override not applied:\n%s", doc)
		}
	}
}

func TestVideoYAMLs_IPv6HostIsBracketed(t *testing.T) {
	t.Parallel()
	agent, err := buildAgentVideoYAML(videoTestEP, "2001:db8::1", videoAgentP, videoTestLink)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(agent, "address: '[2001:db8::1]:8890'\n") || !strings.Contains(agent, "token_url: https://[2001:db8::1]:8443/v1/token\n") {
		t.Fatalf("ipv6 not bracketed:\n%s", agent)
	}
}

func TestVideoYAMLs_RejectIncompleteInputs(t *testing.T) {
	t.Parallel()
	badPort := videoTestEP
	badPort.SRTPort = 0
	cases := []struct {
		name string
		run  func() error
	}{
		{"agent_port", func() error {
			_, err := buildAgentVideoYAML(badPort, "r.example", videoAgentP, videoTestLink)
			return err
		}},
		{"agent_no_host", func() error {
			_, err := buildAgentVideoYAML(videoTestEP, " ", videoAgentP, videoTestLink)
			return err
		}},
		{"agent_nil_link", func() error {
			_, err := buildAgentVideoYAML(videoTestEP, "r.example", videoAgentP, uuid.Nil)
			return err
		}},
		{"agent_no_cert_path", func() error {
			_, err := buildAgentVideoYAML(videoTestEP, "r.example", AgentPaths{}, videoTestLink)
			return err
		}},
		{"gcs_port", func() error {
			_, err := buildGCSConnectorVideoYAML(badPort, "r.example", videoGCSP, videoTestLink, 1)
			return err
		}},
		{"gcs_nil_link", func() error {
			_, err := buildGCSConnectorVideoYAML(videoTestEP, "r.example", videoGCSP, uuid.Nil, 1)
			return err
		}},
		{"gcs_no_data_dir", func() error {
			_, err := buildGCSConnectorVideoYAML(videoTestEP, "r.example", GCSConnectorPaths{CAFile: "a", CertFile: "b", KeyFile: "c"}, videoTestLink, 1)
			return err
		}},
	}
	for _, tc := range cases {
		if err := tc.run(); err == nil {
			t.Fatalf("%s: expected an error", tc.name)
		}
	}
}

func TestBuildConnectionPackageZip_VideoConfigsAreOptional(t *testing.T) {
	t.Parallel()
	base := packageContents{
		dmLink:           certBundle{caPEM: "ca", clientPEM: "c", clientKey: "k"},
		gcsController:    certBundle{caPEM: "ca", clientPEM: "gc", clientKey: "gk"},
		agentYAML:        "agent: true\n",
		gcsConnectorYAML: "connector: true\n",
	}
	raw, err := buildConnectionPackageZip(base)
	if err != nil {
		t.Fatal(err)
	}
	got := readZip(t, raw)
	for _, name := range []string{"dm_link/video.yaml", "gcs_controller/connector-video.yaml"} {
		if _, ok := got[name]; ok {
			t.Fatalf("%s must be absent without video config", name)
		}
	}
	base.agentVideoYAML, base.gcsVideoYAML = "video: a\n", "video: g\n"
	raw, err = buildConnectionPackageZip(base)
	if err != nil {
		t.Fatal(err)
	}
	got = readZip(t, raw)
	if string(got["dm_link/video.yaml"]) != "video: a\n" || string(got["gcs_controller/connector-video.yaml"]) != "video: g\n" {
		t.Fatalf("video configs not packaged: %q %q", got["dm_link/video.yaml"], got["gcs_controller/connector-video.yaml"])
	}
	if _, ok := got["gcs_controller/video.yaml"]; ok {
		t.Fatal("agent video.yaml leaked into gcs_controller")
	}
}

// The launchers are run by PowerShell 5.1 / cmd / bash on devices: they must
// be ASCII, and they must hand over to the installer inside the software zip.
func TestPackageLaunchers(t *testing.T) {
	t.Parallel()
	for name, body := range map[string][]byte{
		"install.sh": dmLinkInstallScript, "dm README": dmLinkReadme,
		"install.ps1": gcsInstallScript, "install.cmd": gcsInstallLauncher, "gcs README": gcsReadme,
	} {
		for i, b := range body {
			if b >= 0x80 {
				t.Fatalf("%s: non-ASCII byte at offset %d", name, i)
			}
		}
	}
	for _, want := range []string{
		"mavlink-device-agent-*.zip", "installer/install.sh", `--package-dir "${here}" "$@"`, "python3 -m zipfile",
	} {
		if !strings.Contains(string(dmLinkInstallScript), want) {
			t.Fatalf("install.sh missing %q", want)
		}
	}
	for _, want := range []string{
		"mavlink-device-gcs-connector-*.zip", "'installer'", "'install.ps1'", "-PackageDir $PSScriptRoot @args", "-Verb RunAs",
	} {
		if !strings.Contains(string(gcsInstallScript), want) {
			t.Fatalf("install.ps1 missing %q", want)
		}
	}
	if !strings.Contains(string(gcsInstallLauncher), `"%~dp0install.ps1" %*`) || !strings.Contains(string(gcsInstallLauncher), "\r\n") {
		t.Fatalf("install.cmd must start install.ps1 from its own folder and use CRLF: %q", gcsInstallLauncher)
	}
	if strings.Contains(string(dmLinkInstallScript), "\r") {
		t.Fatal("install.sh must use LF line endings")
	}
}
