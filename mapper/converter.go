package mapper

import "reflect"

// Converter 类型化转换器。
// 记录返回值类型，使映射配置可以在初始化期校验类型，
// 而不是等到执行 Map 时才报错。
type Converter[S any] struct {
	targetType reflect.Type
	convert    func(S) (any, error)
}

// Convert 由转换函数构造类型化转换器。
// S 为源类型，T 为返回值类型，均由函数签名推断。
//
// 例：
//
//	CreateMap[UserDTO, User]().
//		ForMember("Status", mapper.Convert(func(u User) (int, error) {
//			return int(u.Status), nil
//		}))
func Convert[S any, T any](fn func(S) (T, error)) Converter[S] {
	return Converter[S]{
		targetType: reflect.TypeOf((*T)(nil)).Elem(),
		convert: func(source S) (any, error) {
			return fn(source)
		},
	}
}
