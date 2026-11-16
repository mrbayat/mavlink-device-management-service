package dto

import "mavlink-device-management-service/internal/domain/user"

// RoleResponse is one system role on the wire.
type RoleResponse struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// FromCatalogRole maps a catalog role to the HTTP body.
func FromCatalogRole(r user.CatalogRole) RoleResponse {
	return RoleResponse{
		Name:        string(r.Name),
		Description: r.Description,
	}
}

// FromRoleCatalog maps catalog roles to HTTP items.
func FromRoleCatalog(items []user.CatalogRole) []RoleResponse {
	out := make([]RoleResponse, 0, len(items))
	for _, item := range items {
		out = append(out, FromCatalogRole(item))
	}
	return out
}
