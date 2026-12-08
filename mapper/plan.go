package mapper

import (
	"fmt"
	"reflect"
)

// fieldPlan 描述一个目标字段的赋值方式。
// 在初始化期构建，执行期直接按下标访问，
// 避免每次映射都调用 Field(i) / FieldByName。
type fieldPlan struct {
	// name 目标字段名，用于错误信息。
	name string

	// destinationIndex 目标字段在结构体中的下标。
	destinationIndex int

	// sourceIndex 源字段的索引路径，自定义映射不使用。
	sourceIndex []int

	// sourceName 源字段名，用于错误信息。
	sourceName string

	// sourceType 源字段类型。
	sourceType reflect.Type

	// sourceAccessible 源字段是否导出。
	sourceAccessible bool

	// destinationType 目标字段类型，转换时使用。
	destinationType reflect.Type

	// needConvert 源类型是否需要显式转换。
	needConvert bool

	// nested 源与目标是不同的结构体类型，需要递归调用嵌套映射。
	nested bool

	// custom 自定义映射，nil 表示走默认映射。
	custom func(source, field reflect.Value) error
}

// buildPlan 解析每个目标字段的来源并校验默认映射的类型。
// 显式配置由 validateMapping 预先校验，包括被优先规则覆盖的配置。
func buildPlan[D any, S any](m *Mapping[D, S]) ([]fieldPlan, error) {
	destinationType := m.destinationType

	plan := make([]fieldPlan, 0, destinationType.NumField())

	for i := 0; i < destinationType.NumField(); i++ {
		destinationField := destinationType.Field(i)

		// 非导出字段无法设置，跳过。
		if destinationField.PkgPath != "" {
			continue
		}

		name := destinationField.Name

		if m.ignored[name] {
			continue
		}

		// 自定义映射优先。
		if custom, ok := m.customFields[name]; ok {
			plan = append(plan, fieldPlan{
				name:             name,
				destinationIndex: i,
				custom:           custom.mapValue,
			})

			continue
		}

		sourceField, ok := m.resolveSourceField(name)
		if !ok {
			// 源字段不存在，留零值。
			continue
		}

		nested := isNestedCandidate(sourceField.Type, destinationField.Type)
		sourceAccessible := sourceField.IsExported()
		_, explicit := m.sourceFields[name]
		if !explicit && sourceAccessible && !nested {
			if err := validateFieldType(sourceField.Type, destinationField.Type); err != nil {
				return nil, fmt.Errorf("mapper: default mapping field %s: %w", name, err)
			}
		}

		plan = append(plan, fieldPlan{
			name:             name,
			destinationIndex: i,
			sourceIndex:      sourceField.Index,
			sourceName:       sourceField.Name,
			sourceType:       sourceField.Type,
			sourceAccessible: sourceAccessible,
			destinationType:  destinationField.Type,
			nested:           nested,
			needConvert:      !sourceField.Type.AssignableTo(destinationField.Type),
		})
	}

	return plan, nil
}

// nestedRefs 返回字段计划中引用的嵌套映射键，
// 供 Initialize 校验嵌套配置是否齐全。
func (m *compiledMapping) nestedRefs() []mapKey {
	var refs []mapKey

	for i := range m.plan {
		item := &m.plan[i]

		if !item.nested {
			continue
		}

		refs = append(refs, mapKey{
			source:      baseType(item.sourceType),
			destination: baseType(item.destinationType),
		})
	}

	return refs
}
