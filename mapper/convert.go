package mapper

import (
	"fmt"
	"reflect"
)

// 类型族，用于判断隐式转换是否安全。
const (
	familyNone = iota
	familyNumeric
	familyString
	familyBool
)

// familyOf 返回类型所属的族。
func familyOf(kind reflect.Kind) int {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return familyNumeric
	case reflect.String:
		return familyString
	case reflect.Bool:
		return familyBool
	default:
		return familyNone
	}
}

// canConvert 判断源类型能否赋值或安全转换为目标类型。
//
// 允许：
//   - 直接可赋值（类型相同、目标为接口等）
//   - 同族转换：数值之间互转、命名类型与其底层类型互转、bool 之间
//
// 拒绝跨族转换，例如 int -> string（Go 允许按 rune 转换，语义不明）、
// string -> int、[]byte <-> string、结构体之间的转换。
//
// 注意：数值族内部允许窄化（如 int64 -> int8），可能发生截断，
// 与 Go 自身的显式转换行为一致。
func canConvert(source reflect.Type, destination reflect.Type) bool {
	if source.AssignableTo(destination) {
		return true
	}

	if !source.ConvertibleTo(destination) {
		return false
	}

	family := familyOf(source.Kind())

	return family != familyNone && family == familyOf(destination.Kind())
}

// isNestedCandidate 判断字段是否应通过嵌套映射递归转换。
// 条件：源与目标都是结构体（可带指针层），且不能直接赋值或同族转换。
// 例如 u.Dept -> dto.DeptDTO，需要另行注册 Dept -> DeptDTO 的映射配置。
func isNestedCandidate(
	source reflect.Type,
	destination reflect.Type,
) bool {
	if source.AssignableTo(destination) {
		return false
	}

	if canConvert(source, destination) {
		return false
	}

	return baseType(source).Kind() == reflect.Struct &&
		baseType(destination).Kind() == reflect.Struct
}

// convertValue 把源值转换为目标类型。
func convertValue(
	source reflect.Value,
	destination reflect.Type,
) (reflect.Value, error) {
	if source.Type().AssignableTo(destination) {
		return source, nil
	}

	if !canConvert(source.Type(), destination) {
		return reflect.Value{}, fmt.Errorf(
			"%w: cannot convert %s to %s",
			ErrIncompatibleType,
			source.Type(),
			destination,
		)
	}

	return source.Convert(destination), nil
}
