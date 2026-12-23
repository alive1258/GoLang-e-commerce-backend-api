package pagination

import "strings"

type Params struct {
	Page  int
	Limit int
}

type Meta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

func New(page, limit int) Params {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return Params{Page: page, Limit: limit}
}

func (p Params) Offset() int {
	return (p.Page - 1) * p.Limit
}

func (p Params) BuildMeta(total int64) Meta {
	totalPages := (total + int64(p.Limit) - 1) / int64(p.Limit)
	return Meta{
		Page:       p.Page,
		Limit:      p.Limit,
		Total:      total,
		TotalPages: totalPages,
	}
}

// AllowedSort validates a user-supplied sort column against an allowlist.
// Returns the validated column name or "" if not allowed.
func AllowedSort(input string, allowlist []string) string {
	if input == "" {
		return ""
	}
	lower := strings.ToLower(strings.TrimSpace(input))
	for _, a := range allowlist {
		if strings.ToLower(a) == lower {
			return a
		}
	}
	return ""
}