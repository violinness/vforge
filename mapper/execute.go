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

// execute 按字段计划把源值写入目标值。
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

	for i := range m.plan {
		item := &m.plan[i]

		destinationFieldValue := destination.Field(item.destinationIndex)

		// 1. 自定义字段映射。
		if item.custom != nil {
			if err := item.custom.mapValue(rawSource, destination); err != nil {
				return fmt.Errorf(
					"mapper: custom mapping field %s failed: %w",
					item.name,
					err,
				)
			}

			continue
		}

		if item.sourceIndex == nil {
			continue
		}

		// 2. 按索引路径取源字段，嵌入指针为 nil 时跳过。
		sourceFieldValue, ok := fieldByIndex(sourceValue, item.sourceIndex)
		if !ok {
			continue
		}

		if !item.sourceAccessible {
			return fmt.Errorf(
				"mapper: source field %s is not accessible",
				item.sourceName,
			)
		}

		// 3. 需要转换时走 convertValue，否则直接赋值。
		if !item.needConvert {
			destinationFieldValue.Set(sourceFieldValue)
			continue
		}

		converted, err := convertValue(
			sourceFieldValue,
			item.destinationType,
		)
		if err != nil {
			return fmt.Errorf(
				"mapper: cannot map field %s: %w",
				item.name,
				err,
			)
		}

		destinationFieldValue.Set(converted)
	}

	return nil
}
