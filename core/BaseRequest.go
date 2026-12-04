package core

// BaseRequest 通用请求
type BaseRequest[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}
