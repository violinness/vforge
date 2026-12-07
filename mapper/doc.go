// Package mapper 提供基于反射的结构体映射。
//
// 配置在初始化期完成校验并预编译成字段计划，执行期只按下标访问字段，
// 单次映射在百纳秒量级，不随字段数量做线性扫描。
//
// # 用法
//
// 全局默认实例：进程启动时初始化一次，业务代码不需要注入任何依赖。
//
//	err := mapper.Initialize(
//		mapper.CreateMap[UserDTO, User]().MapFrom("UserName", "Name"),
//	)
//	dto, err := mapper.Map[UserDTO](user)
//
// 模块自治：每个模块导出自己的配置列表，由启动入口汇总到同一个实例。
//
//	func Mappings() []mapper.Config {
//		return []mapper.Config{
//			mapper.CreateMap[UserDTO, User]().MapFrom("UserName", "Name"),
//		}
//	}
//
//	m, err := mapper.New(append(user.Mappings(), order.Mappings()...)...)
//	dto, err := mapper.MapWith[UserDTO](m, user)
//
// 独立实例用于单元测试与多套配置场景，实例之间互不影响；
// 实例是只读快照，可以安全地在多个 goroutine 之间共享。
//
// # 映射规则
//
// 源字段解析顺序：MapFrom 显式指定 > 同名字段 > WithNameConverter 名称转换。
// 目标字段在源中找不到对应字段时保持零值，不视为错误。
// 字段名拼错、类型不兼容、嵌套配置缺失都会在初始化期报错，
// 不会推迟到执行期。
//
// # 类型转换
//
// 只允许同族转换：数值之间、命名类型与其底层类型、bool 之间。
// 跨族转换（int -> string、string -> int、[]byte 与 string 互转、
// 结构体之间）一律拒绝，需要时请用 ForMember 显式转换。
//
// # 语义
//
// 映射是浅拷贝：指针、切片、map 字段直接赋值，源与目标共享底层数据。
// 修改目标里的切片元素会影响源，需要隔离时请自行深拷贝。
//
// 源为 nil 指针时返回零值目标，不报错；MapTo 遇到 nil 源时保持目标不变。
// MapList 的 nil 与空切片都返回空切片，JSON 序列化为 [] 而不是 null。
//
// 嵌套结构体（结构体到结构体且不能直接赋值）会递归查找同一实例内的
// 映射配置，深度上限 16 层；源字段为 nil 指针时目标保持零值。
//
// # 错误
//
// 所有错误都包装了哨兵错误，应使用 errors.Is 判断而不是匹配字符串：
//
//	if errors.Is(err, mapper.ErrMappingNotFound) {
//		// 这一对类型没有注册映射配置
//	}
//
// # 诊断
//
// Report 返回可读文本，Mappings 返回结构化信息，
// 用于排查"为什么这个字段没有映射上"。
package mapper
