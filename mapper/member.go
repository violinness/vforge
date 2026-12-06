package mapper

import (
	"fmt"
	"reflect"
)

type fieldMapper struct {
	mapValue func(source reflect.Value, destination reflect.Value) error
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

// ForMember 自定义目标字段映射。
func (m *Mapping[D, S]) ForMember(
	destinationField string,
	convert func(S) (any, error),
) *Mapping[D, S] {
	m.customFields[destinationField] = fieldMapper{
		mapValue: func(source reflect.Value, destination reflect.Value) error {
			src, ok := source.Interface().(S)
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
				if field.Kind() != reflect.Ptr &&
					field.Kind() != reflect.Interface &&
					field.Kind() != reflect.Map &&
					field.Kind() != reflect.Slice {
					return fmt.Errorf(
						"mapper: cannot assign nil to field %s",
						destinationField,
					)
				}

				field.SetZero()
				return nil
			}

			valueReflect := reflect.ValueOf(value)

			if !valueReflect.Type().AssignableTo(field.Type()) {
				return fmt.Errorf(
					"mapper: cannot assign %s to %s",
					valueReflect.Type(),
					field.Type(),
				)
			}

			field.Set(valueReflect)
			return nil
		},
	}

	return m
}
