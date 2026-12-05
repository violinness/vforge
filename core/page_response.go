package core

// PageResponse 通用页数据返回
type PageResponse[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Success bool   `json:"success"`
	Data    []T    `json:"Data"`
	Total   int    `json:"total"`
}
