package mapper

import (
	"fmt"
	"reflect"
	"sync/atomic"
)

// Mapper 映射器实例，持有已提交的配置快照。
// 实例之间互不影响，测试与多套配置场景可以各自构建。
type Mapper struct {
	snapshot atomic.Pointer[registrySnapshot]
}

// defaultMapper 包级默认实例，由 Initialize 提交。
var defaultMapper atomic.Pointer[Mapper]

// New 构建一个独立的映射器实例。
// 所有配置校验通过后才会提交，任何一条失败都不会产生半成品实例。
func New(mappings ...mappingConfig) (*Mapper, error) {
	prepared, err := prepareAll(mappings)
	if err != nil {
		return nil, err
	}

	m := &Mapper{}
	m.snapshot.Store(&registrySnapshot{mappings: prepared})

	return m, nil
}

// Initialize 初始化包级默认实例，只允许成功一次。
// 初始化失败不会污染全局状态，可以修正配置后重试。
func Initialize(mappings ...mappingConfig) error {
	if defaultMapper.Load() != nil {
		return fmt.Errorf("mapper: already initialized")
	}

	m, err := New(mappings...)
	if err != nil {
		return err
	}

	if !defaultMapper.CompareAndSwap(nil, m) {
		return fmt.Errorf("mapper: already initialized")
	}

	return nil
}

// Default 返回包级默认实例；尚未初始化时返回 nil。
func Default() *Mapper {
	return defaultMapper.Load()
}

// lookup 按去指针后的底层类型查找映射配置。
func (m *Mapper) lookup(
	source reflect.Type,
	destination reflect.Type,
) (mappingExecutor, bool) {
	if m == nil {
		return nil, false
	}

	snapshot := m.snapshot.Load()
	if snapshot == nil {
		return nil, false
	}

	entry, ok := snapshot.mappings[mapKey{
		source:      baseType(source),
		destination: baseType(destination),
	}]
	if !ok {
		return nil, false
	}

	executor, ok := entry.(mappingExecutor)

	return executor, ok
}

// initialized 判断实例是否持有已提交的配置。
func (m *Mapper) initialized() bool {
	return m != nil && m.snapshot.Load() != nil
}

// MapTo 把源对象写入调用方提供的目标对象。
// 非泛型入口，适合目标对象已存在或需要复用内存的场景。
//
//	var dto UserDTO
//	err := m.MapTo(&dto, user)
//
// 源为 nil 时保持目标对象不变。
func (m *Mapper) MapTo(destination any, source any) error {
	if !m.initialized() {
		return fmt.Errorf("mapper: not initialized")
	}

	destinationPointer := reflect.ValueOf(destination)

	if !destinationPointer.IsValid() ||
		destinationPointer.Kind() != reflect.Ptr ||
		destinationPointer.IsNil() {
		return fmt.Errorf("mapper: destination must be a non-nil pointer")
	}

	// 支持 **T 形式的目标，逐层分配后拿到可设置的结构体值。
	target := allocate(destinationPointer.Elem())

	if target.Kind() != reflect.Struct {
		return fmt.Errorf(
			"mapper: destination %s must be a struct",
			target.Type(),
		)
	}

	rawSource := reflect.ValueOf(source)

	if _, ok := indirect(rawSource); !ok {
		// nil 源：保持目标不变。
		return nil
	}

	executor, ok := m.lookup(rawSource.Type(), target.Type())
	if !ok {
		return fmt.Errorf(
			"mapper: mapping configuration not found from %s to %s",
			rawSource.Type(),
			target.Type(),
		)
	}

	return executor.execute(m, rawSource, target, 0)
}

// mapValue 映射核心逻辑，按源值写入新分配的目标值。
func mapValue[D any](m *Mapper, rawSource reflect.Value) (D, error) {
	var result D

	if !m.initialized() {
		return result, fmt.Errorf("mapper: not initialized")
	}

	sourceValue, ok := indirect(rawSource)
	if !ok {
		// nil 指针源：返回零值目标。
		return result, nil
	}

	if sourceValue.Kind() != reflect.Struct {
		return result, fmt.Errorf(
			"mapper: source %s must be a struct",
			rawSource.Type(),
		)
	}

	destinationType := reflect.TypeOf((*D)(nil)).Elem()

	if baseType(destinationType).Kind() != reflect.Struct {
		return result, fmt.Errorf(
			"mapper: destination %s must be a struct",
			destinationType,
		)
	}

	executor, ok := m.lookup(rawSource.Type(), destinationType)
	if !ok {
		return result, fmt.Errorf(
			"mapper: mapping configuration not found from %s to %s",
			rawSource.Type(),
			destinationType,
		)
	}

	// 目标为指针时先分配，保证拿到可设置的结构体值。
	destinationValue := allocate(reflect.ValueOf(&result).Elem())

	if err := executor.execute(m, rawSource, destinationValue, 0); err != nil {
		return result, err
	}

	return result, nil
}

// MapWith 使用指定实例执行映射。
// 泛型顺序：目标类型、源类型；源类型由实参推断。
func MapWith[D any, S any](m *Mapper, source S) (D, error) {
	return mapValue[D](m, reflect.ValueOf(source))
}

// Map 使用包级默认实例执行映射。
// 源类型由实参推断，调用时只需要写出目标类型：Map[UserDTO](user)。
// 传无类型 nil 时无法推断源类型，需要写全：Map[UserDTO, *User](nil)。
// 源或目标为指针时自动解引用/分配；nil 源返回零值目标，不视为错误。
func Map[D any, S any](source S) (D, error) {
	return MapWith[D, S](defaultMapper.Load(), source)
}
