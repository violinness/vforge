package mapper

import (
	"fmt"
	"reflect"
)

type fieldMapper struct {
	// targetType 转换器的声明返回类型；nil 表示跳过初始化期类型校验。
	targetType reflect.Type

	mapValue func(source reflect.Value, destination reflect.Value) error
}

// ForMember 自定义目标字段映射，使用类型化转换器。
// 转换器的返回值类型会在初始化期校验能否赋值给目标字段。
func (m *Mapping[D, S]) ForMember(
	destinationField string,
	converter Converter[S],
) *Mapping[D, S] {
	return m.registerCustom(
		destinationField,
		converter.targetType,
		converter.convert,
	)
}

// ForMemberAny 自定义目标字段映射，返回类型在运行时才确定。
// 适用于确实需要返回 any 的场景，代价是失去初始化期类型校验。
func (m *Mapping[D, S]) ForMemberAny(
	destinationField string,
	convert func(S) (any, error),
) *Mapping[D, S] {
	return m.registerCustom(destinationField, nil, convert)
}

// registerCustom 登记一条自定义字段映射。
func (m *Mapping[D, S]) registerCustom(
	destinationField string,
	targetType reflect.Type,
	convert func(S) (any, error),
) *Mapping[D, S] {
	m.customFields[destinationField] = fieldMapper{
		targetType: targetType,
		mapValue: func(source reflect.Value, destination reflect.Value) error {
			// 注册时与调用时的指针层级可能不同，先对齐到 S。
			sourceType := reflect.TypeOf((*S)(nil)).Elem()

			adapted, ok := adapt(source, sourceType)
			if !ok {
				return fmt.Errorf(
					"mapper: cannot adapt source %s to %s",
					source.Type(),
					sourceType,
				)
			}

			src, ok := adapted.Interface().(S)
			if !ok {
				return fmt.Errorf("mapper: invalid source type")
			}

			value, err := convert(src)
			if err != nil {
				return err
			}

			field := destination.FieldByName(destinationField)
			if !field.IsValid() || !field.CanSet() {
				return fmt.Errorf(
					"mapper: invalid destination field %s",
					destinationField,
				)
			}

			if value == nil {
				switch field.Kind() {
				case reflect.Ptr, reflect.Interface, reflect.Map, reflect.Slice:
					field.SetZero()
					return nil
				default:
					return fmt.Errorf(
						"mapper: cannot assign nil to field %s",
						destinationField,
					)
				}
			}

			valueReflect := reflect.ValueOf(value)

			converted, err := convertValue(valueReflect, field.Type())
			if err != nil {
				return fmt.Errorf(
					"mapper: field %s: %w",
					destinationField,
					err,
				)
			}

			field.Set(converted)
			return nil
		},
	}

	return m
}

// Ignore 忽略目标字段。
func (m *Mapping[D, S]) Ignore(fields ...string) *Mapping[D, S] {
	for _, field := range fields {
		m.ignored[field] = true
	}

	return m
}

// MapFrom 指定目标字段的来源字段。
func (m *Mapping[D, S]) MapFrom(
	destinationField string,
	sourceField string,
) *Mapping[D, S] {
	m.sourceFields[destinationField] = sourceField
	return m
}

// WithNaming 启用内置命名约定。
// 约定只在同名字段匹配失败后生效，MapFrom 显式配置优先级最高。
func (m *Mapping[D, S]) WithNaming(convention NamingConvention) *Mapping[D, S] {
	m.nameConverter = convention.converter()
	return m
}

// WithNameConverter 启用自定义命名转换。
// convert 接收源字段名，返回目标字段名。
func (m *Mapping[D, S]) WithNameConverter(
	convert func(sourceFieldName string) string,
) *Mapping[D, S] {
	m.nameConverter = convert
	return m
}
