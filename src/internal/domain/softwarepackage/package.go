package softwarepackage

import (
	"encoding/hex"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
)

const (
	maxName        = 128
	maxDescription = 512
	maxVersion     = 64
	maxFilename    = 255
	maxContentType = 128
	checksumLen    = 64
)

// SoftwareType is DMLINK or GCS_CONNECTOR.
type SoftwareType string

const (
	SoftwareTypeDMLink       SoftwareType = "DMLINK"
	SoftwareTypeGCSConnector SoftwareType = "GCS_CONNECTOR"
)

// OSType is LINUX or WINDOWS.
type OSType string

const (
	OSTypeLinux   OSType = "LINUX"
	OSTypeWindows OSType = "WINDOWS"
)

// Status is ACTIVE or INACTIVE.
type Status string

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

// ListFilter is the repository page and optional exact filters.
type ListFilter struct {
	SoftwareType SoftwareType
	OSType       OSType
	Version      string
	Status       Status
	IsLatest     *bool
	Limit        int
	Offset       int
}

// Package is one installable Agent or GCS Connector binary.
type Package struct {
	ID               uuid.UUID
	Name             string
	Description      string
	SoftwareType     SoftwareType
	OSType           OSType
	Version          string
	Status           Status
	IsLatest         bool
	Checksum         string
	BinaryData       []byte
	OriginalFilename string
	ContentType      string
	FileFormat       FileFormat
	FileSize         int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeactivatedAt    *time.Time
	CreatedBy        uuid.UUID
	UpdatedBy        uuid.UUID
	DeactivatedBy    *uuid.UUID
}

// New builds an active package with a UUIDv7 id. checksum must already be the
// SHA-256 hex of binaryData; fileSize must equal len(binaryData).
func New(
	name, description string,
	softwareType SoftwareType,
	osType OSType,
	version, checksum string,
	binaryData []byte,
	originalFilename, contentType string,
	fileSize int64,
	isLatest bool,
	actor uuid.UUID,
) (Package, error) {
	if err := requireActor(actor); err != nil {
		return Package{}, err
	}
	name, err := parseName(name)
	if err != nil {
		return Package{}, err
	}
	desc, err := parseDescription(description)
	if err != nil {
		return Package{}, err
	}
	softwareType, err = parseSoftwareType(softwareType)
	if err != nil {
		return Package{}, err
	}
	osType, err = parseOSType(osType)
	if err != nil {
		return Package{}, err
	}
	version, err = parseVersion(version)
	if err != nil {
		return Package{}, err
	}
	checksum, err = parseChecksum(checksum)
	if err != nil {
		return Package{}, err
	}
	originalFilename, err = parseFilename(originalFilename)
	if err != nil {
		return Package{}, err
	}
	contentType, err = parseContentType(contentType)
	if err != nil {
		return Package{}, err
	}
	if err := validateBinary(binaryData, fileSize); err != nil {
		return Package{}, err
	}
	fileFormat, err := DetectFileFormat(binaryData)
	if err != nil {
		return Package{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Package{}, err
	}
	now := time.Now().UTC()
	return Package{
		ID:               id,
		Name:             name,
		Description:      desc,
		SoftwareType:     softwareType,
		OSType:           osType,
		Version:          version,
		Status:           StatusActive,
		IsLatest:         isLatest,
		Checksum:         checksum,
		BinaryData:       binaryData,
		OriginalFilename: originalFilename,
		ContentType:      contentType,
		FileFormat:       fileFormat,
		FileSize:         fileSize,
		CreatedAt:        now,
		UpdatedAt:        now,
		CreatedBy:        actor,
		UpdatedBy:        actor,
	}, nil
}

// Deactivate marks an active package inactive.
func (p *Package) Deactivate(actor uuid.UUID) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	if p.Status == StatusInactive {
		return domain.ErrAlreadyInactive
	}
	now := time.Now().UTC()
	p.Status = StatusInactive
	p.DeactivatedAt = &now
	p.DeactivatedBy = &actor
	p.UpdatedBy = actor
	p.UpdatedAt = now
	return nil
}

// Activate marks an inactive package active and clears deactivation fields.
func (p *Package) Activate(actor uuid.UUID) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	if p.Status == StatusActive {
		return domain.ErrAlreadyActive
	}
	now := time.Now().UTC()
	p.Status = StatusActive
	p.DeactivatedAt = nil
	p.DeactivatedBy = nil
	p.UpdatedBy = actor
	p.UpdatedAt = now
	return nil
}

func requireActor(actor uuid.UUID) error {
	if actor == uuid.Nil {
		return domain.ErrInvalidCreatedBy
	}
	return nil
}

func parseSoftwareType(t SoftwareType) (SoftwareType, error) {
	switch t {
	case SoftwareTypeDMLink, SoftwareTypeGCSConnector:
		return t, nil
	default:
		return "", domain.ErrInvalidSoftwareType
	}
}

func parseOSType(t OSType) (OSType, error) {
	switch t {
	case OSTypeLinux, OSTypeWindows:
		return t, nil
	default:
		return "", domain.ErrInvalidOSType
	}
}

func parseName(s string) (string, error) {
	return parseRequired(s, maxName, domain.ErrInvalidSoftwarePackageName)
}

func parseDescription(s string) (string, error) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > maxDescription || hasControl(s) {
		return "", domain.ErrInvalidSoftwarePackageDescription
	}
	return s, nil
}

func parseVersion(s string) (string, error) {
	return parseRequired(s, maxVersion, domain.ErrInvalidSoftwarePackageVersion)
}

func parseChecksum(s string) (string, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if len(s) != checksumLen {
		return "", domain.ErrInvalidSoftwarePackageChecksum
	}
	if _, err := hex.DecodeString(s); err != nil {
		return "", domain.ErrInvalidSoftwarePackageChecksum
	}
	return s, nil
}

func parseFilename(s string) (string, error) {
	return parseRequired(s, maxFilename, domain.ErrInvalidSoftwarePackageFilename)
}

func parseContentType(s string) (string, error) {
	return parseRequired(s, maxContentType, domain.ErrInvalidSoftwarePackageContentType)
}

func parseRequired(s string, max int, invalid error) (string, error) {
	s = strings.TrimSpace(s)
	n := utf8.RuneCountInString(s)
	if n < 1 || n > max || hasControl(s) {
		return "", invalid
	}
	return s, nil
}

func validateBinary(data []byte, fileSize int64) error {
	if len(data) == 0 || fileSize <= 0 || fileSize != int64(len(data)) {
		return domain.ErrInvalidSoftwarePackageBinary
	}
	return nil
}

func hasControl(s string) bool {
	return strings.ContainsFunc(s, unicode.IsControl)
}
