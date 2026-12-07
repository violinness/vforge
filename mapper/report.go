package mapper

import (
	"fmt"
	"sort"
	"strings"
)

// FieldKind 目标字段的映射方式。
type FieldKind string

const (
	// FieldMapped 默认同名映射或 MapFrom 显式指定。
	FieldMapped FieldKind = "mapped"

	// FieldCustom ForMember 自定义转换。
	FieldCustom FieldKind = "custom"

	// FieldNested 嵌套结构体递归映射。
	FieldNested FieldKind = "nested"

	// FieldIgnored 通过 Ignore 显式忽略。
	FieldIgnored FieldKind = "ignored"

	// FieldUnmapped 源中无对应字段，保持零值。
	FieldUnmapped FieldKind = "unmapped"

	// FieldUnexported 目标字段未导出，无法设置。
	FieldUnexported FieldKind = "unexported"
)

// FieldInfo 单个目标字段的映射信息。
type FieldInfo struct {
	// Destination 目标字段名。
	Destination string

	// Source 源字段名；自定义、忽略、未映射时为空。
	Source string

	// Kind 映射方式。
	Kind FieldKind

	// Convert 是否需要隐式类型转换。
	Convert bool

	// Note 补充说明。
	Note string
}

// MappingInfo 一条映射配置的诊断信息。
type MappingInfo struct {
	// Source 源类型。
	Source string

	// Destination 目标类型。
	Destination string

	// Fields 按目标结构体字段顺序排列。
	Fields []FieldInfo
}

// mappingReporter 由映射配置实现，用于生成诊断信息。
type mappingReporter interface {
	info() MappingInfo
}

// info 生成当前配置的诊断信息。
func (m *Mapping[D, S]) info() MappingInfo {
	result := MappingInfo{
		Source:      m.sourceType.String(),
		Destination: m.destinationType.String(),
	}

	planned := make(map[string]fieldPlan, len(m.plan))
	for i := range m.plan {
		item := m.plan[i]
		planned[item.name] = item
	}

	for i := 0; i < m.destinationType.NumField(); i++ {
		field := m.destinationType.Field(i)
		name := field.Name

		if field.PkgPath != "" {
			result.Fields = append(result.Fields, FieldInfo{
				Destination: name,
				Kind:        FieldUnexported,
				Note:        "目标字段未导出，无法设置",
			})

			continue
		}

		if m.ignored[name] {
			result.Fields = append(result.Fields, FieldInfo{
				Destination: name,
				Kind:        FieldIgnored,
				Note:        "已通过 Ignore 忽略",
			})

			continue
		}

		item, ok := planned[name]
		if !ok {
			result.Fields = append(result.Fields, FieldInfo{
				Destination: name,
				Kind:        FieldUnmapped,
				Note:        "源中无对应字段，保持零值",
			})

			continue
		}

		switch {
		case item.custom != nil:
			result.Fields = append(result.Fields, FieldInfo{
				Destination: name,
				Kind:        FieldCustom,
				Note:        "ForMember 自定义转换",
			})

		case item.nested:
			result.Fields = append(result.Fields, FieldInfo{
				Destination: name,
				Source:      item.sourceName,
				Kind:        FieldNested,
				Note: fmt.Sprintf(
					"递归 %s -> %s",
					baseType(item.sourceType),
					baseType(item.destinationType),
				),
			})

		default:
			fieldInfo := FieldInfo{
				Destination: name,
				Source:      item.sourceName,
				Kind:        FieldMapped,
				Convert:     item.needConvert,
			}

			if item.needConvert {
				fieldInfo.Note = fmt.Sprintf(
					"转换 %s -> %s",
					item.sourceType,
					item.destinationType,
				)
			}

			result.Fields = append(result.Fields, fieldInfo)
		}
	}

	return result
}

// Mappings 返回实例中所有映射配置的诊断信息，按源类型、目标类型排序。
// 未初始化时返回 nil。
func (m *Mapper) Mappings() []MappingInfo {
	if !m.initialized() {
		return nil
	}

	snapshot := m.snapshot.Load()

	result := make([]MappingInfo, 0, len(snapshot.mappings))

	for _, config := range snapshot.mappings {
		reporter, ok := config.(mappingReporter)
		if !ok {
			continue
		}

		result = append(result, reporter.info())
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Source != result[j].Source {
			return result[i].Source < result[j].Source
		}

		return result[i].Destination < result[j].Destination
	})

	return result
}

// Report 返回可读的文本诊断报告，用于排查"为什么字段没有映射上"。
func (m *Mapper) Report() string {
	if !m.initialized() {
		return "mapper: not initialized"
	}

	infos := m.Mappings()

	var builder strings.Builder

	fmt.Fprintf(&builder, "mapper report: %d mapping(s)\n", len(infos))

	for _, info := range infos {
		fmt.Fprintf(&builder, "\n%s -> %s\n", info.Source, info.Destination)

		for _, field := range info.Fields {
			line := fmt.Sprintf(
				"  %-11s %-20s",
				field.Kind,
				field.Destination,
			)

			if field.Source != "" {
				line += fmt.Sprintf(" <- %s", field.Source)
			}

			if field.Note != "" {
				line += fmt.Sprintf("  (%s)", field.Note)
			}

			builder.WriteString(line + "\n")
		}
	}

	return builder.String()
}

// Mappings 返回包级默认实例的诊断信息。
func Mappings() []MappingInfo {
	return Default().Mappings()
}

// Report 返回包级默认实例的文本诊断报告。
func Report() string {
	return Default().Report()
}
