package mapper

import (
	"reflect"
	"strings"
	"unicode"
)

// NamingConvention 命名约定，用于源字段名到目标字段名的自动转换。
// 约定只在同名字段匹配失败后生效，MapFrom 显式配置优先级最高。
//
// 注意 Go 的导出规则：结构体字段只有首字母大写才能被反射读写。
// 因此 snake_case、camelCase 这类小写开头的名字无法作为映射字段，
// 内置约定只覆盖"两边都是导出字段、但风格不同"的情况：
//
//	源 UserName -> 目标 User_Name   (NamingPascalToSnake)
//	源 User_Name -> 目标 UserName   (NamingSnakeToPascal)
//
// 其他规则（去前缀、批量改名等）请使用 WithNameConverter。
type NamingConvention int

const (
	// NamingNone 关闭命名约定，只按同名字段映射（默认）。
	NamingNone NamingConvention = iota

	// NamingPascalToSnake 源 PascalCase，目标带下划线：UserName -> User_Name。
	NamingPascalToSnake

	// NamingSnakeToPascal 源带下划线，目标 PascalCase：User_Name -> UserName。
	NamingSnakeToPascal
)

// converter 返回命名约定对应的转换函数；未知约定返回 nil。
func (c NamingConvention) converter() func(string) string {
	switch c {
	case NamingPascalToSnake:
		return PascalToSnake
	case NamingSnakeToPascal:
		return SnakeToPascal
	default:
		return nil
	}
}

// PascalToSnake 把 PascalCase 转换为带下划线的形式，保留首字母大写，
// 保证结果仍是 Go 的导出字段名。
//
//	UserName   -> User_Name
//	UserID     -> User_ID
//	HTTPServer -> HTTP_Server
func PascalToSnake(name string) string {
	runes := []rune(name)

	var builder strings.Builder

	for i, current := range runes {
		if !unicode.IsUpper(current) {
			builder.WriteRune(current)
			continue
		}

		if i > 0 && runes[i-1] != '_' {
			previousIsLower := !unicode.IsUpper(runes[i-1])
			nextIsLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])

			if previousIsLower || nextIsLower {
				builder.WriteRune('_')
			}
		}

		builder.WriteRune(current)
	}

	return builder.String()
}

// SnakeToPascal 去掉下划线并把其后的字母转为大写。
//
//	User_Name -> UserName
//	User_ID   -> UserID
func SnakeToPascal(name string) string {
	var builder strings.Builder

	upperNext := false

	for _, current := range name {
		if current == '_' {
			upperNext = true
			continue
		}

		if upperNext {
			builder.WriteRune(unicode.ToUpper(current))
			upperNext = false

			continue
		}

		builder.WriteRune(current)
	}

	return builder.String()
}

// findSourceByConvention 按命名约定在源结构体中查找目标字段对应的源字段。
// 多个源字段转换后同名时，取字段顺序中的第一个。
func findSourceByConvention(
	sourceType reflect.Type,
	destinationName string,
	convert func(string) string,
) (reflect.StructField, bool) {
	if convert == nil {
		return reflect.StructField{}, false
	}

	for i := 0; i < sourceType.NumField(); i++ {
		field := sourceType.Field(i)

		// 只匹配导出字段。
		if field.PkgPath != "" {
			continue
		}

		if convert(field.Name) == destinationName {
			return field, true
		}
	}

	return reflect.StructField{}, false
}

// resolveSourceField 按 MapFrom、同名、命名约定的顺序解析源字段。
func (m *Mapping[D, S]) resolveSourceField(
	destinationName string,
) (reflect.StructField, bool) {
	sourceName := destinationName

	if mapped, ok := m.sourceFields[destinationName]; ok {
		sourceName = mapped
	}

	if field, ok := m.sourceType.FieldByName(sourceName); ok {
		return field, true
	}

	// 显式 MapFrom 指定了源字段但不存在时，不走命名约定兜底，
	// 交由 validateMapping 报错。
	if sourceName != destinationName {
		return reflect.StructField{}, false
	}

	return findSourceByConvention(
		m.sourceType,
		destinationName,
		m.nameConverter,
	)
}
