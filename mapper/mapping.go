package mapper

import "reflect"

type Mapping[D any, S any] struct {
	sourceType      reflect.Type
	destinationType reflect.Type

	ignored      map[string]bool
	sourceFields map[string]string
	customFields map[string]fieldMapper
}

// CreateMap 创建一条映射配置。
// D：目标类型，S：源类型。
func CreateMap[D any, S any]() *Mapping[D, S] {
	return &Mapping[D, S]{
		sourceType:      reflect.TypeOf((*S)(nil)).Elem(),
		destinationType: reflect.TypeOf((*D)(nil)).Elem(),
		ignored:         make(map[string]bool),
		sourceFields:    make(map[string]string),
		customFields:    make(map[string]fieldMapper),
	}
}
