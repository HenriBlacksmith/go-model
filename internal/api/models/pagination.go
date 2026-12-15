package models

type PaginationLinks struct {
	Self  string  `json:"self"`
	First string  `json:"first"`
	Last  string  `json:"last"`
	Prev  *string `json:"prev"`
	Next  *string `json:"next"`
}

type PaginatedResponse[T any] struct {
	PageSize int             `json:"page_size"`
	Page     int             `json:"page"`
	Total    int64           `json:"total"`
	Data     []T             `json:"data"`
	Links    PaginationLinks `json:"links"`
}
