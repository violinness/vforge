package mapper

import (
	"fmt"
	"reflect"
)

// mappingExecutor 执行一条映射配置。
// 抽成接口后，Map 不再依赖具体的 Mapping[D, S] 类型，
// 注册时用值类型、调用时传指针也能命中同一份配置。
type mappingExecutor interface {
	execute(
		owner *Mapper,
		rawSource reflect.Value,
		destination reflect.Value,
		depth int,
	) error
}

// maxNestedDepth 嵌套映射的最大递归深度，防止自引用结构体无限递归。
const maxNestedDepth = 16

// execute 按字段计划把源值写入目标值。
// owner 用于查找嵌套映射配置，rawSource 保留调用方传入的原始形态，
// destination 必须是可设置的结构体值。
func (m *Mapping[D, S]) execute(
	owner *Mapper,
	rawSource reflect.Value,
	destination reflect.Value,
	depth int,
) error {
	if depth > maxNestedDepth {
		return fmt.Errorf(
			"mapper: nested mapping depth exceeds %d",
			maxNestedDepth,
		)
	}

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

		// 3. 嵌套结构体：递归调用对应映射配置。
		if item.nested {
			// 源为 nil 指针时保持目标零值，不分配。
			if _, ok := indirect(sourceFieldValue); !ok {
				continue
			}

			executor, ok := owner.lookup(item.sourceType, item.destinationType)
			if !ok {
				return fmt.Errorf(
					"mapper: nested mapping configuration not found from %s to %s",
					item.sourceType,
					item.destinationType,
				)
			}

			// 目标字段为指针时先分配。
			nestedDestination := allocate(destinationFieldValue)

			if err := executor.execute(
				owner,
				sourceFieldValue,
				nestedDestination,
				depth+1,
			); err != nil {
				return fmt.Errorf(
					"mapper: nested field %s: %w",
					item.name,
					err,
				)
			}

			continue
		}

		// 4. 需要转换时走 convertValue，否则直接赋值。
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
