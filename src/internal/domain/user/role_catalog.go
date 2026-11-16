package user

// CatalogRole is one row from the user_roles catalog.
type CatalogRole struct {
	Name        Role
	Description string
	Assignable  bool
}
