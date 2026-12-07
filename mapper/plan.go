package mapper

import "reflect"

// fieldPlan 描述一个目标字段的赋值方式。
// 在初始化期构建，执行期直接按下标访问，
// 避免每次映射都调用 Field(i) / FieldByName。
type fieldPlan struct {
	// name 目标字段名，用于错误信息。
	name string

	// destinationIndex 目标字段在结构体中的下标。
	destinationIndex int

	// sourceIndex 源字段的索引路径；nil 表示不参与默认映射。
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
	custom *fieldMapper
}

// buildPlan 按配置构建字段计划。
// 调用前必须已通过 validateMapping 校验。
func buildPlan[D any, S any](m *Mapping[D, S]) []fieldPlan {
	sourceType := m.sourceType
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
			customMapping := custom

			plan = append(plan, fieldPlan{
				name:             name,
				destinationIndex: i,
				destinationType:  destinationField.Type,
				custom:           &customMapping,
			})

			continue
		}

		sourceName := name

		if mapped, ok := m.sourceFields[name]; ok {
			sourceName = mapped
		}

		sourceField, ok := sourceType.FieldByName(sourceName)
		if !ok {
			// 源字段不存在，留零值。
			continue
		}

		plan = append(plan, fieldPlan{
			name:             name,
			destinationIndex: i,
			sourceIndex:      sourceField.Index,
			sourceName:       sourceName,
			sourceType:       sourceField.Type,
			sourceAccessible: sourceField.PkgPath == "",
			destinationType:  destinationField.Type,
			nested: isNestedCandidate(
				sourceField.Type,
				destinationField.Type,
			),
			needConvert: !sourceField.Type.
				AssignableTo(destinationField.Type),
		})
	}

	return plan
}

// nestedRefs 返回字段计划中引用的嵌套映射键，
// 供 Initialize 校验嵌套配置是否齐全。
func (m *Mapping[D, S]) nestedRefs() []mapKey {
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
