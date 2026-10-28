package policy

import (
	"sort"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain/grant"
	"mavlink-device-management-service/internal/domain/identity"
)

const (
	EventPublished = "router.policy.published"

	roleDevice = "device"
	roleGCS    = "gcs"
)

// SnapshotIdentity is one active identity in a policy snapshot.
type SnapshotIdentity struct {
	ID          string `json:"id"`
	Role        string `json:"role"`
	Fingerprint string `json:"fingerprint"`
}

// SnapshotGrant is one eligible grant in a policy snapshot.
type SnapshotGrant struct {
	Device string `json:"device"`
	GCS    string `json:"gcs"`
	Mode   string `json:"mode"`
}

// Snapshot is the full policy view at one revision. Arrays are never null.
type Snapshot struct {
	Identities []SnapshotIdentity `json:"identities"`
	Grants     []SnapshotGrant    `json:"grants"`
}

// Message is the Kafka body for router.policy.published. It is not wrapped.
type Message struct {
	EventType   string             `json:"event_type"`
	Revision    int64              `json:"revision"`
	PublishedAt string             `json:"published_at"`
	Identities  []SnapshotIdentity `json:"identities"`
	Grants      []SnapshotGrant    `json:"grants"`
}

// BuildSnapshot keeps only active identities that have a fingerprint, and
// grants whose endpoints are in that set and correctly roled. Identities are
// sorted by id; grants by device then gcs.
func BuildSnapshot(identities []identity.Identity, grants []grant.Grant) Snapshot {
	active := make(map[uuid.UUID]identity.Identity)
	outIDs := make([]SnapshotIdentity, 0)
	for _, id := range identities {
		if id.Status != identity.StatusActive || id.Fingerprint == "" {
			continue
		}
		role, ok := snapshotRole(id.Role)
		if !ok {
			continue
		}
		active[id.ID] = id
		outIDs = append(outIDs, SnapshotIdentity{
			ID:          id.ID.String(),
			Role:        role,
			Fingerprint: id.Fingerprint,
		})
	}
	sort.Slice(outIDs, func(i, j int) bool { return outIDs[i].ID < outIDs[j].ID })

	outGrants := make([]SnapshotGrant, 0)
	for _, g := range grants {
		if g.Status != grant.StatusActive || g.Mode != grant.ModeFullDuplex {
			continue
		}
		dev, okDev := active[g.DeviceID]
		gcs, okGCS := active[g.GCSID]
		if !okDev || !okGCS || dev.Role != identity.RoleDevice || gcs.Role != identity.RoleGCS {
			continue
		}
		outGrants = append(outGrants, SnapshotGrant{
			Device: g.DeviceID.String(),
			GCS:    g.GCSID.String(),
			Mode:   grant.ModeFullDuplex,
		})
	}
	sort.Slice(outGrants, func(i, j int) bool {
		if outGrants[i].Device != outGrants[j].Device {
			return outGrants[i].Device < outGrants[j].Device
		}
		return outGrants[i].GCS < outGrants[j].GCS
	})
	return Snapshot{Identities: outIDs, Grants: outGrants}
}

func snapshotRole(role identity.Role) (string, bool) {
	switch role {
	case identity.RoleDevice:
		return roleDevice, true
	case identity.RoleGCS:
		return roleGCS, true
	default:
		return "", false
	}
}
