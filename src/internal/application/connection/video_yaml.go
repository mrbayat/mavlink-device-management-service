package connection

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"
)

const (
	fileAgentVideoYAML     = "video.yaml"
	fileConnectorVideoYAML = "connector-video.yaml"
)

// Video stream settings every package gets. They are the values proven on the
// real internet path (RTT about 150 ms): SRT latency 400 ms on the Pi and a
// 300 ms reorder window on the ground station gave a clean picture.
const (
	videoCameraWidth       = 1280
	videoCameraHeight      = 720
	videoCameraFPS         = 30
	videoGOP               = 20
	videoSRTLatencyMS      = 400
	videoSRTQueueMS        = 500
	videoReorderWindow     = "300ms"
	videoReorderMaxPackets = 512
	videoOutputHost        = "127.0.0.1"
	videoOutputPort        = 5600
	videoOutputPayloadType = 96
)

// Encoder target bitrate. The Pi encoder treats it as a ceiling and uses about
// 70 % of it. Measured with the 720p USB camera: 2 Mbit/s looked clearly better
// than 1 Mbit/s and 3 Mbit/s only slightly better than 2, because the camera
// itself is the limit. Until the agent adapts its bitrate to the link, a higher
// value is a higher load on a weak uplink.
const (
	VideoDefaultBitrateBPS = 2_000_000
	VideoMinBitrateBPS     = 250_000
	VideoMaxBitrateBPS     = 8_000_000

	// With adaptive bitrate the agent moves between this floor and the target
	// above, following the link. Agents older than 0.2.4 ignore both keys.
	videoAdaptiveFloorBPS = 300_000
)

// VideoEndpoints says where the Video Service is reachable from devices.
// With Enabled false, packages carry no video configuration.
type VideoEndpoints struct {
	Enabled bool
	// Host is the Video Service host; empty means the router address.
	Host      string
	SRTPort   int
	TokenPort int
	WHEPPort  int
	// BitrateBPS is the encoder target on the Pi; 0 means VideoDefaultBitrateBPS.
	BitrateBPS int
	// AdaptiveBitrate lets the agent lower the bitrate on a weak link.
	AdaptiveBitrate bool
}

func (v VideoEndpoints) bitrateBPS() (int, error) {
	if v.BitrateBPS == 0 {
		return VideoDefaultBitrateBPS, nil
	}
	if v.BitrateBPS < VideoMinBitrateBPS || v.BitrateBPS > VideoMaxBitrateBPS {
		return 0, fmt.Errorf("video bitrate %d out of range", v.BitrateBPS)
	}
	return v.BitrateBPS, nil
}

func (v VideoEndpoints) host(routerAddress string) (string, error) {
	host := strings.TrimSpace(v.Host)
	if host == "" {
		host = strings.TrimSpace(routerAddress)
	}
	if host == "" {
		return "", fmt.Errorf("video host is empty")
	}
	for _, port := range []int{v.SRTPort, v.TokenPort, v.WHEPPort} {
		if port < 1 || port > 65535 {
			return "", fmt.Errorf("video port %d out of range", port)
		}
	}
	return host, nil
}

// videoStreamPath is the Video Service path of a DM Link's first camera. The
// agent publishes it and the ground station reads it; both sides must agree.
func videoStreamPath(dmLinkID uuid.UUID) string {
	return "dm/" + dmLinkID.String() + "/cam0"
}

type videoAuthYAML struct {
	Mode       string `yaml:"mode"`
	TokenURL   string `yaml:"token_url"`
	ServerName string `yaml:"server_name"`
	CAFile     string `yaml:"ca_file"`
	CertFile   string `yaml:"cert_file"`
	KeyFile    string `yaml:"key_file"`
	Timeout    string `yaml:"timeout"`
}

func newVideoAuth(host string, tokenPort int, caFile, certFile, keyFile string) videoAuthYAML {
	return videoAuthYAML{
		Mode:       "token",
		TokenURL:   "https://" + net.JoinHostPort(host, strconv.Itoa(tokenPort)) + "/v1/token",
		ServerName: host,
		CAFile:     caFile,
		CertFile:   certFile,
		KeyFile:    keyFile,
		Timeout:    "5s",
	}
}

type agentVideoYAML struct {
	Video agentVideoBody `yaml:"video"`
}

type agentVideoBody struct {
	Enabled bool `yaml:"enabled"`
	Camera  struct {
		Device string `yaml:"device"`
		Width  int    `yaml:"width"`
		Height int    `yaml:"height"`
		FPS    int    `yaml:"fps"`
	} `yaml:"camera"`
	Encoder struct {
		BitrateBPS    int  `yaml:"bitrate_bps"`
		GOP           int  `yaml:"gop"`
		Adaptive      bool `yaml:"adaptive"`
		MinBitrateBPS int  `yaml:"min_bitrate_bps,omitempty"`
	} `yaml:"encoder"`
	SRT struct {
		Address         string `yaml:"address"`
		StreamID        string `yaml:"streamid"`
		LatencyMS       int    `yaml:"latency_ms"`
		PeerIdleTimeout string `yaml:"peer_idle_timeout"`
		Passphrase      string `yaml:"passphrase"`
		QueueMS         int    `yaml:"queue_ms"`
	} `yaml:"srt"`
	Auth           videoAuthYAML `yaml:"auth"`
	StallTimeout   string        `yaml:"stall_timeout"`
	StartupTimeout string        `yaml:"startup_timeout"`
	StatusInterval string        `yaml:"status_interval"`
}

// buildAgentVideoYAML is /etc/mavlink-device-agent/video.yaml for the Pi. It
// uses the same client certificate as agent.yaml.
func buildAgentVideoYAML(v VideoEndpoints, routerAddress string, paths AgentPaths, dmLinkID uuid.UUID) (string, error) {
	host, err := v.host(routerAddress)
	if err != nil {
		return "", err
	}
	bitrate, err := v.bitrateBPS()
	if err != nil {
		return "", err
	}
	caFile := strings.TrimSpace(paths.CAFile)
	certFile := strings.TrimSpace(paths.CertFile)
	keyFile := strings.TrimSpace(paths.KeyFile)
	if caFile == "" || certFile == "" || keyFile == "" || dmLinkID == uuid.Nil {
		return "", fmt.Errorf("agent video yaml inputs incomplete")
	}
	var doc agentVideoYAML
	b := &doc.Video
	b.Enabled = true
	b.Camera.Device = "auto"
	b.Camera.Width, b.Camera.Height, b.Camera.FPS = videoCameraWidth, videoCameraHeight, videoCameraFPS
	b.Encoder.BitrateBPS, b.Encoder.GOP = bitrate, videoGOP
	if v.AdaptiveBitrate {
		b.Encoder.Adaptive = true
		b.Encoder.MinBitrateBPS = min(videoAdaptiveFloorBPS, bitrate)
	}
	b.SRT.Address = net.JoinHostPort(host, strconv.Itoa(v.SRTPort))
	b.SRT.StreamID = "publish:" + videoStreamPath(dmLinkID)
	b.SRT.LatencyMS = videoSRTLatencyMS
	b.SRT.PeerIdleTimeout = "5s"
	b.SRT.Passphrase = ""
	b.SRT.QueueMS = videoSRTQueueMS
	b.Auth = newVideoAuth(host, v.TokenPort, caFile, certFile, keyFile)
	b.StallTimeout, b.StartupTimeout, b.StatusInterval = "3s", "10s", "10s"
	return marshalYAML(&doc)
}

type connectorVideoYAML struct {
	Video connectorVideoBody `yaml:"video"`
}

type connectorVideoBody struct {
	Enabled     bool          `yaml:"enabled"`
	WHEPBaseURL string        `yaml:"whep_base_url"`
	Path        string        `yaml:"path"`
	Auth        videoAuthYAML `yaml:"auth"`
	Output      struct {
		Host              string `yaml:"host"`
		Port              int    `yaml:"port"`
		PayloadType       int    `yaml:"payload_type"`
		ReorderWindow     string `yaml:"reorder_window"`
		ReorderMaxPackets int    `yaml:"reorder_max_packets"`
	} `yaml:"output"`
	NoMediaTimeout string `yaml:"no_media_timeout"`
	StatusInterval string `yaml:"status_interval"`
}

// buildGCSConnectorVideoYAML is connector-video.yaml for the ground station.
// Certificate paths are the ones connector.yaml uses for the same GCS.
func buildGCSConnectorVideoYAML(
	v VideoEndpoints,
	routerAddress string,
	paths GCSConnectorPaths,
	dmLinkID uuid.UUID,
	gcsIdentifierID int64,
) (string, error) {
	host, err := v.host(routerAddress)
	if err != nil {
		return "", err
	}
	dataDir := strings.TrimRight(strings.TrimSpace(paths.DataDir), `/\`)
	caFile := strings.TrimSpace(paths.CAFile)
	certFile := strings.TrimSpace(paths.CertFile)
	keyFile := strings.TrimSpace(paths.KeyFile)
	if dataDir == "" || caFile == "" || certFile == "" || keyFile == "" || dmLinkID == uuid.Nil {
		return "", fmt.Errorf("gcs connector video yaml inputs incomplete")
	}
	idDir := strconv.FormatInt(gcsIdentifierID, 10)
	var doc connectorVideoYAML
	b := &doc.Video
	b.Enabled = true
	b.WHEPBaseURL = "https://" + net.JoinHostPort(host, strconv.Itoa(v.WHEPPort))
	b.Path = videoStreamPath(dmLinkID)
	b.Auth = newVideoAuth(host, v.TokenPort,
		windowsCertPath(dataDir, idDir, caFile),
		windowsCertPath(dataDir, idDir, certFile),
		windowsCertPath(dataDir, idDir, keyFile),
	)
	b.Output.Host, b.Output.Port, b.Output.PayloadType = videoOutputHost, videoOutputPort, videoOutputPayloadType
	b.Output.ReorderWindow, b.Output.ReorderMaxPackets = videoReorderWindow, videoReorderMaxPackets
	b.NoMediaTimeout, b.StatusInterval = "3s", "10s"
	return marshalYAML(&doc)
}

func marshalYAML(doc any) (string, error) {
	raw, err := yaml.Marshal(doc)
	if err != nil {
		return "", err
	}
	if len(raw) == 0 {
		return "", fmt.Errorf("empty yaml")
	}
	return string(raw), nil
}
