package mapper

import (
	"fmt"
	"reflect"
)

// Map 根据已经初始化的映射配置执行对象转换。
// 泛型顺序：目标类型、源类型。
func Map[D any, S any](source S) (D, error) {
	var result D

	sourceType := reflect.TypeOf((*S)(nil)).Elem()
	destinationType := reflect.TypeOf((*D)(nil)).Elem()

	// 获取源对象的反射值。
	sourceValue := reflect.ValueOf(source)

	if !sourceValue.IsValid() || sourceValue.Kind() != reflect.Struct {
		return result, fmt.Errorf("mapper: source %s must be a struct", sourceType)
	}

	// 获取目标对象的反射值。
	destinationValue := reflect.ValueOf(&result).Elem()

	if destinationValue.Kind() != reflect.Struct {
		return result, fmt.Errorf(
			"mapper: destination %s must be a struct",
			destinationType,
		)
	}

	// 构建映射查找键。
	key := mapKey{
		source:      sourceType,
		destination: destinationType,
	}

	// 从全局 Registry 获取映射配置。
	registry.RLock()

	if !registry.initialized {
		registry.RUnlock()
		return result, fmt.Errorf("mapper: not initialized")
	}

	entry, exists := registry.mappings[key]

	registry.RUnlock()

	if !exists {
		return result, fmt.Errorf(
			"mapper: mapping configuration not found from %s to %s",
			sourceType,
			destinationType,
		)
	}

	// 检查映射配置类型。
	config, ok := entry.(*Mapping[D, S])
	if !ok {
		return result, fmt.Errorf(
			"mapper: invalid mapping configuration from %s to %s",
			sourceType,
			destinationType,
		)
	}

	// 遍历目标结构体字段。
	for i := 0; i < destinationValue.NumField(); i++ {
		destinationField := destinationType.Field(i)
		destinationFieldValue := destinationValue.Field(i)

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
		if config.ignored[fieldName] {
			continue
		}

		// 2. 自定义字段映射。
		if custom, ok := config.customFields[fieldName]; ok {
			if err := custom.mapValue(sourceValue, destinationValue); err != nil {
				return result, fmt.Errorf(
					"mapper: custom mapping field %s failed: %w",
					fieldName,
					err,
				)
			}

			continue
		}

		// 3. 获取源字段名称。
		sourceFieldName := fieldName

		if name, ok := config.sourceFields[fieldName]; ok {
			sourceFieldName = name
		}

		sourceFieldValue := sourceValue.FieldByName(sourceFieldName)

		// 源字段不存在，跳过。
		if !sourceFieldValue.IsValid() {
			continue
		}

		// 源字段不可访问，返回错误。
		if !sourceFieldValue.CanInterface() {
			return result, fmt.Errorf(
				"mapper: source field %s is not accessible",
				sourceFieldName,
			)
		}

		// 检查字段类型是否兼容。
		if !sourceFieldValue.Type().AssignableTo(destinationFieldValue.Type()) {
			return result, fmt.Errorf(
				"mapper: cannot map field %s: %s to %s",
				fieldName,
				sourceFieldValue.Type(),
				destinationFieldValue.Type(),
			)
		}

		destinationFieldValue.Set(sourceFieldValue)
	}

	return result, nil
}
