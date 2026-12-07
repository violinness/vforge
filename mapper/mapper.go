package mapper

import (
	"fmt"
	"reflect"
)

// Map 根据已经初始化的映射配置执行对象转换。
// 泛型顺序：目标类型、源类型。
// 源类型由实参推断，调用时只需要写出目标类型：Map[UserDTO](user)。
// 传无类型 nil 时无法推断源类型，需要写全：Map[UserDTO, *User](nil)。
// 源或目标为指针时自动解引用/分配；nil 源返回零值目标，不视为错误。
func Map[D any, S any](source S) (D, error) {
	var result D

	sourceType := reflect.TypeOf((*S)(nil)).Elem()
	destinationType := reflect.TypeOf((*D)(nil)).Elem()

	// 保留原始值，供 ForMember 的类型化转换器使用。
	rawSource := reflect.ValueOf(source)

	sourceValue, ok := indirect(rawSource)
	if !ok {
		// nil 指针源：返回零值目标。
		return result, nil
	}

	if sourceValue.Kind() != reflect.Struct {
		return result, fmt.Errorf("mapper: source %s must be a struct", sourceType)
	}

	if baseType(destinationType).Kind() != reflect.Struct {
		return result, fmt.Errorf(
			"mapper: destination %s must be a struct",
			destinationType,
		)
	}

	// 构建映射查找键，按去指针后的底层类型匹配。
	executor, ok := lookup(sourceType, destinationType)
	if !ok {
		if registry.Load() == nil {
			return result, fmt.Errorf("mapper: not initialized")
		}

		return result, fmt.Errorf(
			"mapper: mapping configuration not found from %s to %s",
			sourceType,
			destinationType,
		)
	}

	// 目标为指针时先分配，保证拿到可设置的结构体值。
	destinationValue := allocate(reflect.ValueOf(&result).Elem())

	if err := executor.execute(rawSource, destinationValue, 0); err != nil {
		return result, err
	}

	return result, nil
}
