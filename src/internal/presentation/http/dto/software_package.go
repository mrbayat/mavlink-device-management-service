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
	IsLatest         bool    `json:"is_latest"`
	Checksum         string  `json:"checksum"`
	OriginalFilename string  `json:"original_filename"`
	ContentType      string  `json:"content_type"`
	FileFormat       string  `json:"file_format"`
	FileSize         int64   `json:"file_size"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
	DeactivatedAt    *string `json:"deactivated_at"`
	CreatedBy        string  `json:"created_by"`
	UpdatedBy        string  `json:"updated_by"`
	DeactivatedBy    *string `json:"deactivated_by"`
}

// SoftwarePackageListItem is one package on a list page (lean fields only).
type SoftwarePackageListItem struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	SoftwareType  string  `json:"software_type"`
	OSType        string  `json:"os_type"`
	Version       string  `json:"version"`
	Status        string  `json:"status"`
	IsLatest      bool    `json:"is_latest"`
	ContentType   string  `json:"content_type"`
	FileFormat    string  `json:"file_format"`
	FileSize      int64   `json:"file_size"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
	DeactivatedAt *string `json:"deactivated_at"`
	CreatedBy     string  `json:"created_by"`
	UpdatedBy     string  `json:"updated_by"`
	DeactivatedBy *string `json:"deactivated_by"`
}

// SoftwarePackageListResponse is a page of packages.
type SoftwarePackageListResponse struct {
	Items []SoftwarePackageListItem `json:"items"`
	Limit int                       `json:"limit"`
	Page  int                       `json:"page"`
}

// FromSoftwarePackage maps a domain package to the HTTP create/detail body.
func FromSoftwarePackage(pkg softwarepackage.Package) SoftwarePackageResponse {
	return SoftwarePackageResponse{
		ID:               pkg.ID.String(),
		Name:             pkg.Name,
		Description:      pkg.Description,
		SoftwareType:     string(pkg.SoftwareType),
		OSType:           string(pkg.OSType),
		Version:          pkg.Version,
		Status:           string(pkg.Status),
		IsLatest:         pkg.IsLatest,
		Checksum:         pkg.Checksum,
		OriginalFilename: pkg.OriginalFilename,
		ContentType:      pkg.ContentType,
		FileFormat:       string(pkg.FileFormat),
		FileSize:         pkg.FileSize,
		CreatedAt:        rfc3339UTC(pkg.CreatedAt),
		UpdatedAt:        rfc3339UTC(pkg.UpdatedAt),
		DeactivatedAt:    rfc3339UTCPtr(pkg.DeactivatedAt),
		CreatedBy:        pkg.CreatedBy.String(),
		UpdatedBy:        pkg.UpdatedBy.String(),
		DeactivatedBy:    uuidStringPtr(pkg.DeactivatedBy),
	}
}

// FromSoftwarePackageListItem maps a domain package to a lean list row.
func FromSoftwarePackageListItem(pkg softwarepackage.Package) SoftwarePackageListItem {
	return SoftwarePackageListItem{
		ID:            pkg.ID.String(),
		Name:          pkg.Name,
		SoftwareType:  string(pkg.SoftwareType),
		OSType:        string(pkg.OSType),
		Version:       pkg.Version,
		Status:        string(pkg.Status),
		IsLatest:      pkg.IsLatest,
		ContentType:   pkg.ContentType,
		FileFormat:    string(pkg.FileFormat),
		FileSize:      pkg.FileSize,
		CreatedAt:     rfc3339UTC(pkg.CreatedAt),
		UpdatedAt:     rfc3339UTC(pkg.UpdatedAt),
		DeactivatedAt: rfc3339UTCPtr(pkg.DeactivatedAt),
		CreatedBy:     pkg.CreatedBy.String(),
		UpdatedBy:     pkg.UpdatedBy.String(),
		DeactivatedBy: uuidStringPtr(pkg.DeactivatedBy),
	}
}

// FromSoftwarePackages maps a page of packages to lean list items.
func FromSoftwarePackages(items []softwarepackage.Package) []SoftwarePackageListItem {
	out := make([]SoftwarePackageListItem, 0, len(items))
	for _, item := range items {
		out = append(out, FromSoftwarePackageListItem(item))
	}
	return out
}
