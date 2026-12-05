package core

// PageResponse 通用页数据返回
type PageResponse[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Success bool   `json:"success"`
	Data    []T    `json:"Data"`
	Total   int    `json:"total"`
}

// PageSuccess 创建成功分页响应
func PageSuccess[T any](data []T, total int) PageResponse[T] {
	return PageResponse[T]{
		Code:    0,
		Message: "",
		Success: true,
		Data:    data,
		Total:   total,
	}
}

// PageSuccessWithMessage 创建带消息的成功分页响应
func PageSuccessWithMessage[T any](message string, data []T, total int) PageResponse[T] {
	return PageResponse[T]{
		Code:    0,
		Message: message,
		Success: true,
		Data:    data,
		Total:   total,
	}
}

// PageError 创建失败分页响应
func PageError[T any](message string, code int) PageResponse[T] {
	return PageResponse[T]{
		Code:    code,
		Message: message,
		Success: false,
		Data:    []T{},
		Total:   0,
	}
}
