package mapper

import (
	"fmt"
	"reflect"
)

// mappingExecutor 执行一条映射配置。
// 抽成接口后，Map 不再依赖具体的 Mapping[D, S] 类型，
// 注册时用值类型、调用时传指针也能命中同一份配置。
type mappingExecutor interface {
	execute(rawSource reflect.Value, destination reflect.Value) error
}

// execute 按配置把源值写入目标值。
// rawSource 保留调用方传入的原始形态，destination 必须是可设置的结构体值。
func (m *Mapping[D, S]) execute(
	rawSource reflect.Value,
	destination reflect.Value,
) error {
	sourceValue, ok := indirect(rawSource)
	if !ok {
		return nil
	}

	if sourceValue.Kind() != reflect.Struct ||
		destination.Kind() != reflect.Struct {
		return fmt.Errorf(
			"mapper: source and destination must be structs",
		)
	}

	destinationType := destination.Type()

	// 遍历目标结构体字段。
	for i := 0; i < destination.NumField(); i++ {
		destinationField := destinationType.Field(i)
		destinationFieldValue := destination.Field(i)

		// 跳过非导出字段。
		if destinationField.PkgPath != "" {
			continue
		}

		// 跳过不可设置字段。
		if !destinationFieldValue.CanSet() {
			continue
		}

		fieldName := destinationField.Name

		// 1. 忽略字段。
		if m.ignored[fieldName] {
			continue
		}

		// 2. 自定义字段映射。
		if custom, ok := m.customFields[fieldName]; ok {
			if err := custom.mapValue(rawSource, destination); err != nil {
				return fmt.Errorf(
					"mapper: custom mapping field %s failed: %w",
					fieldName,
					err,
				)
			}

			continue
		}

		// 3. 获取源字段名称。
		sourceFieldName := fieldName

		if name, ok := m.sourceFields[fieldName]; ok {
			sourceFieldName = name
		}

		sourceFieldValue := sourceValue.FieldByName(sourceFieldName)

		// 源字段不存在，跳过。
		if !sourceFieldValue.IsValid() {
			continue
		}

		// 源字段不可访问，返回错误。
		if !sourceFieldValue.CanInterface() {
			return fmt.Errorf(
				"mapper: source field %s is not accessible",
				sourceFieldName,
			)
		}

		// 检查字段类型是否兼容。
		if !sourceFieldValue.Type().AssignableTo(destinationFieldValue.Type()) {
			return fmt.Errorf(
				"mapper: cannot map field %s: %s to %s",
				fieldName,
				sourceFieldValue.Type(),
				destinationFieldValue.Type(),
			)
		}

		destinationFieldValue.Set(sourceFieldValue)
	}

	return nil
}
