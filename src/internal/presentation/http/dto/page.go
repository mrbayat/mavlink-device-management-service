package dto

// PageResponse is the uniform envelope for every paginated list endpoint.
type PageResponse[T any] struct {
	Items []T `json:"items"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Count int `json:"count"`
}

// NewPage builds a page envelope. A nil items slice becomes an empty JSON array.
func NewPage[T any](items []T, page, limit, count int) PageResponse[T] {
	if items == nil {
		items = []T{}
	}
	return PageResponse[T]{
		Items: items,
		Page:  page,
		Limit: limit,
		Count: count,
	}
}
