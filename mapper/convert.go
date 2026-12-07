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

// isFloatKind 判断是否为浮点类型。
func isFloatKind(kind reflect.Kind) bool {
	return kind == reflect.Float32 || kind == reflect.Float64
}

// isSignedKind 判断是否为有符号整数类型。
func isSignedKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return true
	default:
		return false
	}
}

// floatMantissa 返回浮点类型尾数位宽，即能精确表示的整数位宽上限。
// float32 为 24 位，float64 为 53 位。
func floatMantissa(kind reflect.Kind) int {
	if kind == reflect.Float32 {
		return 24
	}

	return 53
}

// isLosslessNumeric 判断两个数值类型之间的转换是否不丢失信息。
//
// 只放行下面 33 种无损组合（int、uint 按 64 位平台计）：
//
//	int8    -> int int16 int32 int64 float32 float64
//	int16   -> int int32 int64 float32 float64
//	int32   -> int int64 float64
//	int     -> int64
//	int64   -> int
//	uint8   -> uint uint16 uint32 uint64 float32 float64
//	uint16  -> uint uint32 uint64 float32 float64
//	uint32  -> uint uint64 float64
//	uint    -> uint64
//	uint64  -> uint
//	float32 -> float64
//
// 其余组合一律视为有损，需要调用方用 ForMember + Convert 显式转换：
//   - 窄化：int64 -> int8，高位被丢弃；
//   - 符号互转：int -> uint 负值回绕，uint8 -> int8 大值变负；
//   - 浮点转整数：float64 -> int，小数被截断且可能溢出；
//   - 整数转浮点超出尾数位宽：int64 -> float64 精度丢失；
//   - float64 -> float32：精度丢失，超出范围变 ±Inf。
func isLosslessNumeric(source, destination reflect.Type) bool {
	sourceKind := source.Kind()
	destinationKind := destination.Kind()

	if sourceKind == destinationKind {
		return true
	}

	sourceFloat := isFloatKind(sourceKind)
	destinationFloat := isFloatKind(destinationKind)

	switch {
	case sourceFloat && destinationFloat:
		return source.Bits() < destination.Bits()
	case sourceFloat:
		// 浮点转整数：小数部分必然丢失，且可能超出整数范围。
		return false
	case destinationFloat:
		return source.Bits() <= floatMantissa(destinationKind)
	case isSignedKind(sourceKind) != isSignedKind(destinationKind):
		// 有符号与无符号互转：负值回绕或大值变负。
		return false
	default:
		// 同为有符号或无符号：只有位宽不缩小时才无损。
		return source.Bits() <= destination.Bits()
	}
}

// canConvert 判断源类型能否赋值或无损转换到目标类型。
//
// 允许：
//   - 直接可赋值（类型相同、目标为接口等）
//   - 数值族内部的无损转换，见 isLosslessNumeric
//   - 命名类型与其底层类型互转（bool、string 同族）
//
// 拒绝跨族转换，例如 int -> string（Go 允许按 rune 转换，语义不明）、
// string -> int、[]byte <-> string、结构体之间的转换。
//
// 也拒绝数值族内部所有有损转换（窄化、符号互转、浮点与整数互转、
// 精度损失）。这些转换在初始化期报 ErrIncompatibleType，
// 需要时请用 ForMember + Convert 显式转换，由调用方决定截断策略。
func canConvert(source reflect.Type, destination reflect.Type) bool {
	if source.AssignableTo(destination) {
		return true
	}

	if !source.ConvertibleTo(destination) {
		return false
	}

	switch familyOf(source.Kind()) {
	case familyNumeric:
		if familyOf(destination.Kind()) != familyNumeric {
			return false
		}

		return isLosslessNumeric(source, destination)
	case familyBool:
		return destination.Kind() == reflect.Bool
	case familyString:
		return destination.Kind() == reflect.String
	default:
		return false
	}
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

// conversionError 构造类型不兼容错误。
// 数值族之间的失败属于有损转换，额外提示调用方显式处理。
func conversionError(source reflect.Type, destination reflect.Type) error {
	reason := "incompatible types"

	if familyOf(source.Kind()) == familyNumeric &&
		familyOf(destination.Kind()) == familyNumeric {
		reason = "lossy numeric conversion, use ForMember to convert explicitly"
	}

	return fmt.Errorf(
		"%w: cannot convert %s to %s (%s)",
		ErrIncompatibleType,
		source,
		destination,
		reason,
	)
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
		return reflect.Value{}, conversionError(source.Type(), destination)
	}

	return source.Convert(destination), nil
}
