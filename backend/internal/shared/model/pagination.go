package model

import "math"

const (
	DefaultPage        = 1
	DefaultPerPage     = 20
	MaxPerPage         = 100
	MaxDeliverableRows = 1000
)

// PaginationQuery represents global pagination and ordering parameters.
type PaginationQuery struct {
	Page    int    `query:"page"`
	PerPage int    `query:"per_page"`
	SortBy  string `query:"sort_by"`
	SortDir string `query:"sort_dir"`
}

func (p PaginationQuery) Normalize(defaultSortBy string) PaginationQuery {
	if p.Page <= 0 {
		p.Page = DefaultPage
	}
	if p.PerPage <= 0 {
		p.PerPage = DefaultPerPage
	}
	if p.SortBy == "" {
		p.SortBy = defaultSortBy
	}
	if p.SortDir == "" {
		p.SortDir = "desc"
	}

	return p
}

func (p PaginationQuery) Offset() int {
	return (p.Page - 1) * p.PerPage
}

// PaginationMeta is the global pagination metadata envelope returned by all list endpoints.
type PaginationMeta struct {
	Page           int  `json:"page"`
	PerPage        int  `json:"per_page"`
	Total          int  `json:"total"`
	TotalPages     int  `json:"total_pages"`
	MaxDeliverable int  `json:"max_deliverable"`
	Truncated      bool `json:"truncated"`
}

func NewPaginationMeta(page, perPage, totalMatching, maxDeliverable int) PaginationMeta {
	truncated := false
	effectiveTotal := totalMatching
	if maxDeliverable > 0 && totalMatching > maxDeliverable {
		effectiveTotal = maxDeliverable
		truncated = true
	}
	totalPages := 1
	if effectiveTotal > 0 && perPage > 0 {
		totalPages = int(math.Ceil(float64(effectiveTotal) / float64(perPage)))
	}
	return PaginationMeta{
		Page:           page,
		PerPage:        perPage,
		Total:          effectiveTotal,
		TotalPages:     totalPages,
		MaxDeliverable: maxDeliverable,
		Truncated:      truncated,
	}
}

// PaginatedResponse is the global list response envelope.
type PaginatedResponse[T any] struct {
	Data []T            `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// APIResponse is the global single/collection response envelope without pagination.
type APIResponse[T any] struct {
	Data T `json:"data"`
}
