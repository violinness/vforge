package mapper

import "reflect"

// baseType 去掉所有指针层级，返回底层类型。
func baseType(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	return t
}

// indirect 逐层解引用源值。
// 遇到 nil 指针时返回 ok=false，由调用方决定按零值处理。
func indirect(v reflect.Value) (reflect.Value, bool) {
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return reflect.Value{}, false
		}

		v = v.Elem()
	}

	return v, true
}

// allocate 逐层解引用目标值，指针层为 nil 时先分配。
// 传入的值必须可设置（CanSet），通常来自 reflect.ValueOf(&result).Elem()。
func allocate(v reflect.Value) reflect.Value {
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}

		v = v.Elem()
	}

	return v
}

// adapt 把值调整为指定类型，用于抹平调用方与注册时的指针层级差异。
func adapt(v reflect.Value, target reflect.Type) (reflect.Value, bool) {
	if v.Type() == target {
		return v, true
	}

	// 目标是值、当前是指针：解引用。
	if v.Kind() == reflect.Ptr && v.Type().Elem() == target {
		if v.IsNil() {
			return reflect.Value{}, false
		}

		return v.Elem(), true
	}

	// 目标是指针、当前是值：复制到可寻址的新值后取地址。
	if target.Kind() == reflect.Ptr && target.Elem() == v.Type() {
		pointer := reflect.New(v.Type())
		pointer.Elem().Set(v)

		return pointer, true
	}

	return reflect.Value{}, false
}

// fieldByIndex 按索引路径逐层取字段。
// 路径中途遇到 nil 嵌入指针时返回 ok=false，而不是像
// reflect.Value.FieldByIndex 那样 panic。
func fieldByIndex(v reflect.Value, index []int) (reflect.Value, bool) {
	for i, x := range index {
		if i > 0 && v.Kind() == reflect.Ptr {
			if v.IsNil() {
				return reflect.Value{}, false
			}

			v = v.Elem()
		}

		v = v.Field(x)
	}

	return v, true
}
