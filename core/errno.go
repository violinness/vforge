package core

import "errors"

// 错误码，沿用 XY.Tool.Lib.ApiErrors 的原值。
// 业务项目在自己的码段扩展，不与这里冲突。
const (
	CodeGlobal  = -1   // 全局错误
	CodeDefault = 1    // 默认错误
	CodeInvalid = 2    // 参数错误
	CodeLogin   = 1000 // 登录错误
	CodeAuth    = 1001 // 鉴权错误
	CodeForbid  = 3000 // 权限错误
)

// Error 带错误码的错误，对应 C# ApiException。
// 实现 Go 的 error 接口，只在服务内部流动，不直接返回给前端。
type Error struct {
	Code    int    // → ApiException.ErrCode
	Message string // → ApiException.ErrMsg
	Details string // → ApiException.Details → Response.InternalMsg
}

func (e *Error) Error() string { return e.Message }

// NewError 创建带码错误。
func NewError(code int, message string) error {
	return &Error{Code: code, Message: message}
}

// NewErrorWithDetails 创建带内部排查信息的错误。
func NewErrorWithDetails(code int, message, details string) error {
	return &Error{Code: code, Message: message, Details: details}
}

// CodeOf 提取错误码，对应 GlobalExceptionFilter 的分流逻辑。
// nil → 0；*Error → 其 Code；其他 → CodeGlobal(-1)。
func CodeOf(err error) int {
	if err == nil {
		return 0
	}
	var target *Error
	if errors.As(err, &target) {
		return target.Code
	}
	return CodeGlobal
}

// DetailsOf 提取内部信息，用于填 Response.InternalMsg。
// 非 *Error 返回空串，避免泄露第三方 error 的原始文本。
func DetailsOf(err error) string {
	if err == nil {
		return ""
	}
	var target *Error
	if errors.As(err, &target) {
		return target.Details
	}
	return ""
}
