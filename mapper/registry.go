package mapper

import (
	"fmt"
	"reflect"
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
// 供提交前校验嵌套配置是否齐全。
type nestedCollector interface {
	nestedRefs() []mapKey
}

// registrySnapshot 是不可变的配置快照。
// 提交之后读路径不再需要加锁。
type registrySnapshot struct {
	mappings map[mapKey]mappingConfig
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

// prepareAll 校验全部配置并返回可以提交的映射表。
// 任何一条配置失败都不会产生半成品结果。
func prepareAll(mappings []mappingConfig) (map[mapKey]mappingConfig, error) {
	prepared := make(map[mapKey]mappingConfig, len(mappings))

	for _, mapping := range mappings {
		if mapping == nil {
			return nil, fmt.Errorf("mapper: mapping cannot be nil")
		}

		key, cloned, err := mapping.prepare()
		if err != nil {
			return nil, fmt.Errorf("mapper: prepare mapping failed: %w", err)
		}

		if _, exists := prepared[key]; exists {
			return nil, fmt.Errorf(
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
				return nil, fmt.Errorf(
					"mapper: nested mapping configuration not found from %s to %s, required by %s",
					ref.source,
					ref.destination,
					key.destination,
				)
			}
		}
	}

	return prepared, nil
}
