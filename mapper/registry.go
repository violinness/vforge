package mapper

import (
	"fmt"
	"reflect"
	"sync"
)

type mapKey struct {
	source      reflect.Type
	destination reflect.Type
}

// mappingConfig 表示一条可以准备并注册的映射配置。
type mappingConfig interface {
	prepare() (mapKey, mappingConfig, error)
}

var registry = struct {
	sync.RWMutex

	mappings    map[mapKey]mappingConfig
	initialized bool
}{
	mappings: make(map[mapKey]mappingConfig),
}

// prepare 验证 Mapping 并创建独立副本。
func (m *Mapping[D, S]) prepare() (mapKey, mappingConfig, error) {
	if m == nil {
		return mapKey{}, nil, fmt.Errorf("mapper: mapping cannot be nil")
	}

	if err := validateMapping(m); err != nil {
		return mapKey{}, nil, err
	}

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
	registry.RLock()
	initialized := registry.initialized
	registry.RUnlock()

	if initialized {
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

	// 所有配置准备完成后，一次性提交。
	registry.Lock()
	defer registry.Unlock()

	// 防止并发初始化。
	if registry.initialized {
		return fmt.Errorf("mapper: already initialized")
	}

	registry.mappings = prepared
	registry.initialized = true

	return nil
}
