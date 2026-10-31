package dto

import (
	"mavlink-device-management-service/internal/domain/softwarepackage"
)

// SoftwarePackageResponse is one package on the wire without the binary payload.
type SoftwarePackageResponse struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Description      string  `json:"description"`
	SoftwareType     string  `json:"software_type"`
	OSType           string  `json:"os_type"`
	Version          string  `json:"version"`
	Status           string  `json:"status"`
	Checksum         string  `json:"checksum"`
	OriginalFilename string  `json:"original_filename"`
	ContentType      string  `json:"content_type"`
	FileSize         int64   `json:"file_size"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
	DeactivatedAt    *string `json:"deactivated_at"`
	CreatedBy        string  `json:"created_by"`
	UpdatedBy        string  `json:"updated_by"`
	DeactivatedBy    *string `json:"deactivated_by"`
}

// FromSoftwarePackage maps a domain package to the HTTP body.
func FromSoftwarePackage(pkg softwarepackage.Package) SoftwarePackageResponse {
	return SoftwarePackageResponse{
		ID:               pkg.ID.String(),
		Name:             pkg.Name,
		Description:      pkg.Description,
		SoftwareType:     string(pkg.SoftwareType),
		OSType:           string(pkg.OSType),
		Version:          pkg.Version,
		Status:           string(pkg.Status),
		Checksum:         pkg.Checksum,
		OriginalFilename: pkg.OriginalFilename,
		ContentType:      pkg.ContentType,
		FileSize:         pkg.FileSize,
		CreatedAt:        rfc3339UTC(pkg.CreatedAt),
		UpdatedAt:        rfc3339UTC(pkg.UpdatedAt),
		DeactivatedAt:    rfc3339UTCPtr(pkg.DeactivatedAt),
		CreatedBy:        pkg.CreatedBy.String(),
		UpdatedBy:        pkg.UpdatedBy.String(),
		DeactivatedBy:    uuidStringPtr(pkg.DeactivatedBy),
	}
}
