package mapper

import "errors"

// 哨兵错误。调用方应使用 errors.Is 判断，而不是匹配错误字符串。
//
//	if errors.Is(err, mapper.ErrMappingNotFound) {
//		// 忘记注册这一对类型的映射配置
//	}
var (
	// ErrNotInitialized 实例尚未提交过任何配置。
	ErrNotInitialized = errors.New("mapper: not initialized")

	// ErrAlreadyInitialized 默认实例已经初始化过，Initialize 只允许成功一次。
	ErrAlreadyInitialized = errors.New("mapper: already initialized")

	// ErrMappingNotFound 找不到指定类型对的映射配置。
	ErrMappingNotFound = errors.New("mapper: mapping configuration not found")

	// ErrNotStruct 源或目标不是结构体。
	ErrNotStruct = errors.New("mapper: source and destination must be structs")

	// ErrInvalidDestination MapTo 的目标必须是非 nil 指针。
	ErrInvalidDestination = errors.New("mapper: destination must be a non-nil pointer")

	// ErrFieldNotFound 配置里引用的字段在类型中不存在。
	ErrFieldNotFound = errors.New("mapper: field does not exist")

	// ErrFieldNotExported 字段未导出，反射无法读写。
	ErrFieldNotExported = errors.New("mapper: field is not exported")

	// ErrIncompatibleType 源类型无法赋值给目标类型，也不在允许的同族转换范围内。
	ErrIncompatibleType = errors.New("mapper: incompatible field type")

	// ErrNilMapping 传入了 nil 配置。
	ErrNilMapping = errors.New("mapper: mapping cannot be nil")

	// ErrDuplicateMapping 同一类型对注册了多条配置。
	ErrDuplicateMapping = errors.New("mapper: duplicate mapping")

	// ErrDepthExceeded 嵌套映射超过最大递归深度，通常是自引用结构体。
	ErrDepthExceeded = errors.New("mapper: nested mapping depth exceeded")
)
