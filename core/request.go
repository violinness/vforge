package core

// Request 通用请求
type Request[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}
