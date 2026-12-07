package mapper

import (
	"fmt"
	"reflect"
)

// validateMapping 校验一条映射配置。
func validateMapping[D any, S any](m *Mapping[D, S]) error {
	sourceType := m.sourceType
	destinationType := m.destinationType

	// 源类型和目标类型必须是结构体。
	if sourceType.Kind() != reflect.Struct ||
		destinationType.Kind() != reflect.Struct {
		return ErrNotStruct
	}

	// 检查 Ignore 配置的目标字段。
	for fieldName := range m.ignored {
		if _, err := validateField(destinationType, fieldName); err != nil {
			return fmt.Errorf("mapper: Ignore: %w", err)
		}
	}

	// 检查 MapFrom 配置。
	for destinationName, sourceName := range m.sourceFields {
		destinationField, err := validateField(
			destinationType,
			destinationName,
		)
		if err != nil {
			return fmt.Errorf("mapper: MapFrom: %w", err)
		}

		sourceField, err := validateField(sourceType, sourceName)
		if err != nil {
			return fmt.Errorf("mapper: MapFrom: %w", err)
		}

		if err := validateFieldType(
			sourceField.Type,
			destinationField.Type,
		); err != nil && !isNestedCandidate(
			sourceField.Type,
			destinationField.Type,
		) {
			return fmt.Errorf(
				"mapper: MapFrom field %s: %w",
				destinationName,
				err,
			)
		}
	}

	// 检查 ForMember 配置的目标字段。
	for fieldName, custom := range m.customFields {
		destinationField, err := validateField(destinationType, fieldName)
		if err != nil {
			return fmt.Errorf("mapper: ForMember: %w", err)
		}

		// 类型化转换器在初始化期校验返回值类型。
		if custom.targetType == nil {
			continue
		}

		if err := validateFieldType(
			custom.targetType,
			destinationField.Type,
		); err != nil {
			return fmt.Errorf(
				"mapper: ForMember field %s: %w",
				fieldName,
				err,
			)
		}
	}

	// 检查默认同名映射的字段类型。
	for i := 0; i < destinationType.NumField(); i++ {
		destinationField := destinationType.Field(i)

		// 跳过非导出字段。
		if destinationField.PkgPath != "" {
			continue
		}

		fieldName := destinationField.Name

		_, hasSourceMapping := m.sourceFields[fieldName]

		if m.ignored[fieldName] ||
			hasSourceMapping ||
			m.customFields[fieldName].mapValue != nil {
			continue
		}

		sourceField, ok := m.resolveSourceField(fieldName)
		if !ok {
			// 默认映射允许源结构体不存在对应字段。
			continue
		}

		if sourceField.PkgPath != "" {
			continue
		}

		if err := validateFieldType(
			sourceField.Type,
			destinationField.Type,
		); err != nil && !isNestedCandidate(
			sourceField.Type,
			destinationField.Type,
		) {
			return fmt.Errorf(
				"mapper: default mapping field %s: %w",
				fieldName,
				err,
			)
		}
	}

	return nil
}

// validateField 检查字段是否存在且可导出。
func validateField(
	typ reflect.Type,
	fieldName string,
) (reflect.StructField, error) {
	field, ok := typ.FieldByName(fieldName)
	if !ok {
		return reflect.StructField{}, fmt.Errorf(
			"%w: %q in %s",
			ErrFieldNotFound,
			fieldName,
			typ,
		)
	}

	if field.PkgPath != "" {
		return reflect.StructField{}, fmt.Errorf(
			"%w: %q in %s",
			ErrFieldNotExported,
			fieldName,
			typ,
		)
	}

	return field, nil
}

// validateFieldType 检查源字段能否赋值或无损转换为目标字段。
// 有损转换（窄化、符号互转、浮点与整数互转）在这里被拒绝，
// 需要时由调用方用 ForMember + Convert 显式处理。
func validateFieldType(
	sourceType reflect.Type,
	destinationType reflect.Type,
) error {
	if !canConvert(sourceType, destinationType) {
		return conversionError(sourceType, destinationType)
	}

	return nil
}
