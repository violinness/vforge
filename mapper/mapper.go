package mapper

import (
	"fmt"
	"reflect"
)

// Map 根据已经注册的映射配置执行对象转换。
// 泛型顺序：目标类型、源类型。
func Map[D any, S any](source S) (D, error) {
	var result D

	sourceValue := reflect.ValueOf(source)

	if !sourceValue.IsValid() || sourceValue.Kind() != reflect.Struct {
		return result, fmt.Errorf("mapper: source must be a struct")
	}

	destinationValue := reflect.ValueOf(&result).Elem()

	key := mapKey{
		source:      reflect.TypeOf((*S)(nil)).Elem(),
		destination: reflect.TypeOf((*D)(nil)).Elem(),
	}

	registry.RLock()
	entry, exists := registry.mappings[key]
	registry.RUnlock()

	if !exists {
		return result, fmt.Errorf("mapper: mapping configuration not found")
	}

	config, ok := entry.(*Mapping[D, S])
	if !ok {
		return result, fmt.Errorf("mapper: invalid mapping configuration")
	}

	if !exists {
		return result, fmt.Errorf("mapper: mapping configuration not found")
	}

	destinationType := destinationValue.Type()

	for i := 0; i < destinationValue.NumField(); i++ {
		destinationField := destinationType.Field(i)
		destinationFieldValue := destinationValue.Field(i)

		// 跳过非导出字段
		if destinationField.PkgPath != "" {
			continue
		}

		// 跳过不可设置字段
		if !destinationFieldValue.CanSet() {
			continue
		}

		fieldName := destinationField.Name

		// 忽略字段
		if config.ignored[fieldName] {
			continue
		}

		// 自定义字段映射
		if custom, ok := config.customFields[fieldName]; ok {
			if err := custom.mapValue(sourceValue, destinationValue); err != nil {
				return result, err
			}
			continue
		}

		// 获取源字段名称
		sourceFieldName := fieldName

		if name, ok := config.sourceFields[fieldName]; ok {
			sourceFieldName = name
		}

		sourceFieldValue := sourceValue.FieldByName(sourceFieldName)

		// 源字段不存在，跳过
		if !sourceFieldValue.IsValid() {
			continue
		}

		// 检查字段类型是否兼容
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
