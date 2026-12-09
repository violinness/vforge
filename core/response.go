package core

// Response 通用返回
type Response[T any] struct {
	Code        int    `json:"code"`
	Message     string `json:"message"`
	Data        T      `json:"data"`
	Success     bool   `json:"success"`
	InternalMsg string `json:"internalMsg,omitempty"`
}

// Success 成功返回
func Success[T any](data T) Response[T] {
	return Response[T]{
		Code:    0,
		Message: "",
		Data:    data,
		Success: true,
	}
}

// SuccessWithMessage 成功返回
func SuccessWithMessage[T any](message string, data T) Response[T] {
	return Response[T]{
		Code:    0,
		Message: message,
		Data:    data,
		Success: true,
	}
}

// SetResult 设置返回数据
func SetResult[T any](response Response[any], data T) Response[T] {
	return Response[T]{
		Code:        response.Code,
		Message:     response.Message,
		Data:        data,
		Success:     response.Success,
		InternalMsg: response.InternalMsg,
	}
}

// Fail 失败返回
func Fail[T any](message string, code int, internalMsg string) Response[T] {
	var zero T
	return Response[T]{
		Code:        code,
		Message:     message,
		Data:        zero,
		Success:     false,
		InternalMsg: internalMsg,
	}
}
