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

var registry = struct {
	sync.RWMutex
	mappings map[mapKey]profileConfig
}{
	mappings: make(map[mapKey]profileConfig),
}

func registerMapping[D any, S any](m *Mapping[D, S]) error {
	if err := validateMapping(m); err != nil {
		return err
	}

	key := mapKey{
		source:      m.sourceType,
		destination: m.destinationType,
	}

	registry.Lock()
	defer registry.Unlock()

	if _, exists := registry.mappings[key]; exists {
		return fmt.Errorf("mapper: mapping already registered")
	}

	registry.mappings[key] = m

	return nil
}
