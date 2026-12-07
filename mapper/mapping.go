package mapper

import "reflect"

type Mapping[D any, S any] struct {
	sourceType      reflect.Type
	destinationType reflect.Type

	ignored      map[string]bool
	sourceFields map[string]string
	customFields map[string]fieldMapper

	// nameConverter 命名约定转换函数，nil 表示只按同名字段映射。
	nameConverter func(string) string

	// plan 初始化期构建的字段计划，执行期直接遍历。
	plan []fieldPlan
}

// Config 表示一条可以交给 New / Initialize 的映射配置。
//
// 它是内部配置接口的导出别名，作用是让其他包可以声明 []mapper.Config，
// 从而把各自的映射配置按模块聚合到同一个实例：
//
//	func Mappings() []mapper.Config {
//		return []mapper.Config{
//			mapper.CreateMap[UserDTO, User]().MapFrom("UserName", "Name"),
//		}
//	}
//
//	m, err := mapper.New(append(user.Mappings(), order.Mappings()...)...)
type Config = mappingConfig

// CreateMap 创建一条映射配置。
// D：目标类型，S：源类型。
// 允许 D、S 为指针类型，注册时按去指针后的底层类型记录。
func CreateMap[D any, S any]() *Mapping[D, S] {
	return &Mapping[D, S]{
		sourceType:      baseType(reflect.TypeOf((*S)(nil)).Elem()),
		destinationType: baseType(reflect.TypeOf((*D)(nil)).Elem()),
		ignored:         make(map[string]bool),
		sourceFields:    make(map[string]string),
		customFields:    make(map[string]fieldMapper),
	}
}

// clone 创建 Mapping 配置副本。
// 用于初始化 Registry 时隔离原始配置。
func (m *Mapping[D, S]) clone() *Mapping[D, S] {
	if m == nil {
		return nil
	}

	cloned := &Mapping[D, S]{
		sourceType:      m.sourceType,
		destinationType: m.destinationType,
		ignored:         make(map[string]bool, len(m.ignored)),
		sourceFields:    make(map[string]string, len(m.sourceFields)),
		customFields:    make(map[string]fieldMapper, len(m.customFields)),
		nameConverter:   m.nameConverter,
	}

	for key, value := range m.ignored {
		cloned.ignored[key] = value
	}

	for key, value := range m.sourceFields {
		cloned.sourceFields[key] = value
	}

	for key, value := range m.customFields {
		cloned.customFields[key] = value
	}

	if m.plan != nil {
		cloned.plan = make([]fieldPlan, len(m.plan))
		copy(cloned.plan, m.plan)
	}

	return cloned
}
