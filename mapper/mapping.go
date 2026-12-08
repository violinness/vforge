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
