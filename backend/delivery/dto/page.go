package dto

import "ticketing/shared"

type PageResponse[T any] struct {
	Items    []T `json:"items"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

func NewPageResponse[S, T any](p shared.Paged[S], convert func(S) T) PageResponse[T] {
	items := make([]T, 0, len(p.Items))
	for _, item := range p.Items {
		items = append(items, convert(item))
	}
	return PageResponse[T]{Items: items, Total: p.Total, Page: p.Page.Number, PageSize: p.Page.Size}
}
