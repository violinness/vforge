package mapper

import "reflect"

// findSourceByConvention 按名称转换函数在源结构体中查找目标字段对应的源字段。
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

// resolveSourceField 按 MapFrom、同名、名称转换的顺序解析源字段。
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

	// 显式 MapFrom 指定了源字段但不存在时，不走名称转换兜底，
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
