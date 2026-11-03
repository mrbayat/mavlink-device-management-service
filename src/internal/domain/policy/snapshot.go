package policy

import (
	"sort"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/connection"
	"mavlink-device-management-service/internal/domain/dmlink"
	"mavlink-device-management-service/internal/domain/gcscontroller"
)

const (
	EventPublished = "router.policy.published"

	// ConnectionModeFullDuplex is the only connection mode published to the router.
	ConnectionModeFullDuplex = "full-duplex"
)

// SnapshotEndpoint is one active DM Link or GCS Controller in the router config.
type SnapshotEndpoint struct {
	ID          string `json:"id"`
	Fingerprint string `json:"fingerprint"`
}

// SnapshotConnection is one eligible connection in the router config.
type SnapshotConnection struct {
	DMLink string `json:"dm_link"`
	GCS    string `json:"gcs"`
	Mode   string `json:"mode"`
}

// RouterConfig is the router-facing policy payload under Message.router_config.
type RouterConfig struct {
	DMLink         []SnapshotEndpoint   `json:"dm_link"`
	GCSController  []SnapshotEndpoint   `json:"gcs_controller"`
	Connections    []SnapshotConnection `json:"connections"`
}

// Snapshot is the full policy view at one revision. Arrays are never null.
type Snapshot struct {
	RouterConfig RouterConfig `json:"router_config"`
}

// Message is the Kafka body for router.policy.published. It is not wrapped.
type Message struct {
	EventType    string       `json:"event_type"`
	Revision     int64        `json:"revision"`
	PublishedAt  string       `json:"published_at"`
	RouterConfig RouterConfig `json:"router_config"`
}

// BuildSnapshot keeps only active DM Links and GCS Controllers that have a
// fingerprint, and active connections whose endpoints are in those sets.
// Endpoints are sorted by id; connections by dm_link then gcs.
func BuildSnapshot(
	links []dmlink.Link,
	controllers []gcscontroller.Controller,
	connections []connection.Connection,
) Snapshot {
	activeLinks := make(map[uuid.UUID]struct{})
	outLinks := make([]SnapshotEndpoint, 0)
	for _, link := range links {
		if link.Status != dmlink.StatusActive || link.Fingerprint == "" || link.DeletedAt != nil {
			continue
		}
		activeLinks[link.ID] = struct{}{}
		outLinks = append(outLinks, SnapshotEndpoint{
			ID:          link.ID.String(),
			Fingerprint: link.Fingerprint,
		})
	}
	sort.Slice(outLinks, func(i, j int) bool { return outLinks[i].ID < outLinks[j].ID })

	activeGCS := make(map[uuid.UUID]struct{})
	outGCS := make([]SnapshotEndpoint, 0)
	for _, ctrl := range controllers {
		if ctrl.Status != gcscontroller.StatusActive || ctrl.Fingerprint == "" || ctrl.DeletedAt != nil {
			continue
		}
		activeGCS[ctrl.ID] = struct{}{}
		outGCS = append(outGCS, SnapshotEndpoint{
			ID:          ctrl.ID.String(),
			Fingerprint: ctrl.Fingerprint,
		})
	}
	sort.Slice(outGCS, func(i, j int) bool { return outGCS[i].ID < outGCS[j].ID })

	outConns := make([]SnapshotConnection, 0)
	for _, c := range connections {
		if c.Status != connection.StatusActive {
			continue
		}
		if _, ok := activeLinks[c.DMLinkID]; !ok {
			continue
		}
		if _, ok := activeGCS[c.GCSControllerID]; !ok {
			continue
		}
		outConns = append(outConns, SnapshotConnection{
			DMLink: c.DMLinkID.String(),
			GCS:    c.GCSControllerID.String(),
			Mode:   ConnectionModeFullDuplex,
		})
	}
	sort.Slice(outConns, func(i, j int) bool {
		if outConns[i].DMLink != outConns[j].DMLink {
			return outConns[i].DMLink < outConns[j].DMLink
		}
		return outConns[i].GCS < outConns[j].GCS
	})

	return Snapshot{RouterConfig: RouterConfig{
		DMLink:        outLinks,
		GCSController: outGCS,
		Connections:   outConns,
	}}
}
