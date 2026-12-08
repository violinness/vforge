package mapper

import (
	"fmt"
	"maps"
	"reflect"
)

type mapKey struct {
	source      reflect.Type
	destination reflect.Type
}

// mappingConfig 表示一条可以准备并注册的映射配置。
type mappingConfig interface {
	prepare() (*compiledMapping, error)
}

// registrySnapshot 由 New 构建，发布后只读。
type registrySnapshot struct {
	mappings map[mapKey]*compiledMapping
}

// compiledMapping 持有执行和诊断需要的只读数据。
type compiledMapping struct {
	key     mapKey
	plan    []fieldPlan
	ignored map[string]bool
}

func (m *Mapping[D, S]) prepare() (*compiledMapping, error) {
	if m == nil {
		return nil, ErrNilMapping
	}

	if err := validateMapping(m); err != nil {
		return nil, err
	}

	plan, err := buildPlan(m)
	if err != nil {
		return nil, err
	}

	return &compiledMapping{
		key:     mapKey{source: m.sourceType, destination: m.destinationType},
		plan:    plan,
		ignored: maps.Clone(m.ignored),
	}, nil
}

// prepareAll 校验全部配置并返回可以提交的映射表。
// 任何一条配置失败都不会产生半成品结果。
func prepareAll(mappings []Config) (map[mapKey]*compiledMapping, error) {
	prepared := make(map[mapKey]*compiledMapping, len(mappings))

	for _, mapping := range mappings {
		if mapping == nil {
			return nil, ErrNilMapping
		}

		compiled, err := mapping.prepare()
		if err != nil {
			return nil, fmt.Errorf("mapper: prepare mapping failed: %w", err)
		}

		key := compiled.key
		if _, exists := prepared[key]; exists {
			return nil, fmt.Errorf(
				"%w: from %s to %s",
				ErrDuplicateMapping,
				key.source,
				key.destination,
			)
		}

		prepared[key] = compiled
	}

	// 提交前校验嵌套映射是否齐全，保持"配置期就报错"的契约。
	for key, config := range prepared {
		for _, ref := range config.nestedRefs() {
			if _, exists := prepared[ref]; !exists {
				return nil, fmt.Errorf(
					"%w: from %s to %s, required by %s",
					ErrMappingNotFound,
					ref.source,
					ref.destination,
					key.destination,
				)
			}
		}
	}

	return prepared, nil
}
