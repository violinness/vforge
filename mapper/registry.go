package mapper

import (
	"fmt"
	"reflect"
	"sync/atomic"
)

type mapKey struct {
	source      reflect.Type
	destination reflect.Type
}

// mappingConfig 表示一条可以准备并注册的映射配置。
type mappingConfig interface {
	prepare() (mapKey, mappingConfig, error)
}

// nestedCollector 声明一条配置引用的嵌套映射，
// 供 Initialize 在提交前校验嵌套配置是否齐全。
type nestedCollector interface {
	nestedRefs() []mapKey
}

// registrySnapshot 是不可变的配置快照。
// Initialize 只能成功提交一次，之后读路径不再需要加锁。
type registrySnapshot struct {
	mappings map[mapKey]mappingConfig
}

// registry 保存已提交的配置快照；nil 表示尚未初始化。
var registry atomic.Pointer[registrySnapshot]

// lookup 按去指针后的底层类型查找映射配置。
func lookup(source reflect.Type, destination reflect.Type) (mappingExecutor, bool) {
	snapshot := registry.Load()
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

// prepare 验证 Mapping、构建字段计划并创建独立副本。
func (m *Mapping[D, S]) prepare() (mapKey, mappingConfig, error) {
	if m == nil {
		return mapKey{}, nil, fmt.Errorf("mapper: mapping cannot be nil")
	}

	if err := validateMapping(m); err != nil {
		return mapKey{}, nil, err
	}

	// 校验通过后构建字段计划，执行期直接按下标访问。
	m.plan = buildPlan(m)

	cloned := m.clone()

	key := mapKey{
		source:      cloned.sourceType,
		destination: cloned.destinationType,
	}

	return key, cloned, nil
}

// Initialize 初始化全局 Mapper。
// 所有配置验证成功后，才会一次性提交到 Registry。
func Initialize(mappings ...mappingConfig) error {
	// 检查是否已经初始化。
	if registry.Load() != nil {
		return fmt.Errorf("mapper: already initialized")
	}

	// 在局部构建 Registry，不修改全局状态。
	prepared := make(map[mapKey]mappingConfig, len(mappings))

	for _, mapping := range mappings {
		if mapping == nil {
			return fmt.Errorf("mapper: mapping cannot be nil")
		}

		key, cloned, err := mapping.prepare()
		if err != nil {
			return fmt.Errorf("mapper: prepare mapping failed: %w", err)
		}

		if _, exists := prepared[key]; exists {
			return fmt.Errorf(
				"mapper: duplicate mapping from %s to %s",
				key.source,
				key.destination,
			)
		}

		prepared[key] = cloned
	}

	// 提交前校验嵌套映射是否齐全，保持"配置期就报错"的契约。
	for key, config := range prepared {
		collector, ok := config.(nestedCollector)
		if !ok {
			continue
		}

		for _, ref := range collector.nestedRefs() {
			if _, exists := prepared[ref]; !exists {
				return fmt.Errorf(
					"mapper: nested mapping configuration not found from %s to %s, required by %s",
					ref.source,
					ref.destination,
					key.destination,
				)
			}
		}
	}

	// 所有配置准备完成后，一次性提交；CAS 保证只成功一次。
	if !registry.CompareAndSwap(nil, &registrySnapshot{mappings: prepared}) {
		return fmt.Errorf("mapper: already initialized")
	}

	return nil
}
