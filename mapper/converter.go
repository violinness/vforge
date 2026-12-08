package mapper

import "reflect"

// Converter 类型化转换器。
type Converter[S any] struct {
	targetType reflect.Type
	convert    func(S) (any, error)
}

// Convert 由转换函数构造类型化转换器。
func Convert[S any, T any](fn func(S) (T, error)) Converter[S] {
	return Converter[S]{
		targetType: reflect.TypeOf((*T)(nil)).Elem(),
		convert: func(source S) (any, error) {
			return fn(source)
		},
	}
}
