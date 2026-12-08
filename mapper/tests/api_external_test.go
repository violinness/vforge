package mapper_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/violinness/vforge/mapper"
)

// 本文件以外部包的方式使用 mapper，
// 用来证明公开 API 不依赖任何包内私有符号。

// extUser 外部包测试用的源结构体。
type extUser struct {
	ID   int
	Name string
	Age  int32
}

// extUserDTO 外部包测试用的目标结构体。
type extUserDTO struct {
	ID       int
	UserName string
	Age      int64
}

// extDept 嵌套映射用的源结构体。
type extDept struct {
	ID   int
	Name string
}

// extDeptDTO 嵌套映射用的目标结构体。
type extDeptDTO struct {
	ID       int
	DeptName string
}

// extEmployee 含嵌套字段的源结构体。
type extEmployee struct {
	ID   int
	Dept extDept
}

// extEmployeeDTO 含嵌套字段的目标结构体。
type extEmployeeDTO struct {
	ID   int
	Dept extDeptDTO
}

// userMappings 模拟 user 模块导出的配置列表。
// 关键点：外部包可以声明 []mapper.Config。
func userMappings() []mapper.Config {
	return []mapper.Config{
		mapper.CreateMap[extUserDTO, extUser]().MapFrom("UserName", "Name"),
	}
}

// orgMappings 模拟 org 模块导出的配置列表。
func orgMappings() []mapper.Config {
	return []mapper.Config{
		mapper.CreateMap[extDeptDTO, extDept]().MapFrom("DeptName", "Name"),
		mapper.CreateMap[extEmployeeDTO, extEmployee](),
	}
}

// TestExternalAggregation 多个模块的配置可以聚合到同一个实例。
func TestExternalAggregation(t *testing.T) {
	all := append(userMappings(), orgMappings()...)

	m, err := mapper.New(all...)
	if err != nil {
		t.Fatalf("聚合构建失败: %v", err)
	}

	user, err := mapper.MapWith[extUserDTO](m, extUser{ID: 1, Name: "Tom", Age: 25})
	if err != nil {
		t.Fatalf("user 映射失败: %v", err)
	}

	if user.ID != 1 || user.UserName != "Tom" || user.Age != 25 {
		t.Fatalf("user 映射结果错误: %+v", user)
	}

	// 跨模块的嵌套映射在同一个实例里齐全。
	employee, err := mapper.MapWith[extEmployeeDTO](m, extEmployee{
		ID:   2,
		Dept: extDept{ID: 10, Name: "研发"},
	})
	if err != nil {
		t.Fatalf("嵌套映射失败: %v", err)
	}

	if employee.Dept.DeptName != "研发" {
		t.Fatalf("嵌套映射结果错误: %+v", employee)
	}
}

func TestReportUsesResolvedSourceField(t *testing.T) {
	type source struct{ RawName string }
	type destination struct{ Name string }

	config := mapper.CreateMap[destination, source]().
		WithNameConverter(func(string) string { return "Name" })
	m, err := mapper.New(config)
	if err != nil {
		t.Fatal(err)
	}

	got, err := mapper.MapWith[destination](m, source{RawName: "Ada"})
	if err != nil || got.Name != "Ada" {
		t.Fatalf("MapWith() = %+v, %v", got, err)
	}
	if got := m.Mappings()[0].Fields[0].Source; got != "RawName" {
		t.Errorf("reported source = %q, want RawName", got)
	}
}

// TestExternalInstanceIsolation 两个实例持有不同配置，互不影响。
func TestExternalInstanceIsolation(t *testing.T) {
	userOnly, err := mapper.New(userMappings()...)
	if err != nil {
		t.Fatalf("构建失败: %v", err)
	}

	orgOnly, err := mapper.New(orgMappings()...)
	if err != nil {
		t.Fatalf("构建失败: %v", err)
	}

	if _, err := mapper.MapWith[extUserDTO](userOnly, extUser{Name: "Tom"}); err != nil {
		t.Fatalf("userOnly 应认识 extUser: %v", err)
	}

	if _, err := mapper.MapWith[extUserDTO](orgOnly, extUser{Name: "Tom"}); err == nil {
		t.Fatal("orgOnly 不应认识 extUser")
	}
}

// TestExternalMapListAndMapTo 批量转换与复用目标对象在外部包可用。
func TestExternalMapListAndMapTo(t *testing.T) {
	m, err := mapper.New(userMappings()...)
	if err != nil {
		t.Fatalf("构建失败: %v", err)
	}

	users := []extUser{
		{ID: 1, Name: "Tom", Age: 25},
		{ID: 2, Name: "Jerry", Age: 30},
	}

	dtos, err := mapper.MapListWith[extUserDTO](m, users)
	if err != nil {
		t.Fatalf("批量映射失败: %v", err)
	}

	if len(dtos) != 2 || dtos[0].UserName != "Tom" || dtos[1].UserName != "Jerry" {
		t.Fatalf("批量映射结果错误: %+v", dtos)
	}

	var dto extUserDTO
	if err := m.MapTo(&dto, users[0]); err != nil {
		t.Fatalf("MapTo 失败: %v", err)
	}

	if dto.UserName != "Tom" {
		t.Fatalf("MapTo 结果错误: %+v", dto)
	}

	// 诊断报告在外部包可用。
	if report := m.Report(); report == "" {
		t.Fatal("报告不应为空")
	}
}

// extNode 自引用结构体，用于验证嵌套深度上限。
type extNode struct {
	Value int
	Next  *extNode
}

// extNodeDTO 自引用结构体的目标类型。
type extNodeDTO struct {
	Value int
	Next  *extNodeDTO
}

// TestExternalSentinelErrors 外部包可以用 errors.Is 判断错误类型。
func TestExternalSentinelErrors(t *testing.T) {
	m, err := mapper.New(userMappings()...)
	if err != nil {
		t.Fatalf("构建失败: %v", err)
	}

	cases := []struct {
		name     string
		run      func() error
		sentinel error
	}{
		{
			name: "未注册的类型对",
			run: func() error {
				_, err := mapper.MapWith[extDeptDTO](m, extDept{ID: 1})
				return err
			},
			sentinel: mapper.ErrMappingNotFound,
		},
		{
			name: "实例未初始化",
			run: func() error {
				var nilMapper *mapper.Mapper
				_, err := mapper.MapWith[extUserDTO](nilMapper, extUser{})
				return err
			},
			sentinel: mapper.ErrNotInitialized,
		},
		{
			name: "MapTo 目标不是非 nil 指针",
			run: func() error {
				return m.MapTo(extUserDTO{}, extUser{})
			},
			sentinel: mapper.ErrInvalidDestination,
		},
		{
			name: "目标不是结构体",
			run: func() error {
				_, err := mapper.MapWith[int](m, extUser{})
				return err
			},
			sentinel: mapper.ErrNotStruct,
		},
		{
			name: "MapFrom 目标字段不存在",
			run: func() error {
				_, err := mapper.New(mapper.CreateMap[extUserDTO, extUser]().
					MapFrom("NotExist", "Name"))
				return err
			},
			sentinel: mapper.ErrFieldNotFound,
		},
		{
			name: "字段类型不兼容",
			run: func() error {
				_, err := mapper.New(mapper.CreateMap[extUserDTO, extUser]().
					MapFrom("UserName", "ID"))
				return err
			},
			sentinel: mapper.ErrIncompatibleType,
		},
		{
			name: "传入 nil 配置",
			run: func() error {
				_, err := mapper.New(nil)
				return err
			},
			sentinel: mapper.ErrNilMapping,
		},
		{
			name: "同一类型对重复注册",
			run: func() error {
				all := append(userMappings(), userMappings()...)
				_, err := mapper.New(all...)
				return err
			},
			sentinel: mapper.ErrDuplicateMapping,
		},
		{
			name: "嵌套配置缺失",
			run: func() error {
				_, err := mapper.New(mapper.CreateMap[extEmployeeDTO, extEmployee]())
				return err
			},
			sentinel: mapper.ErrMappingNotFound,
		},
	}

	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			err := item.run()
			if err == nil {
				t.Fatal("应当报错")
			}

			if !errors.Is(err, item.sentinel) {
				t.Fatalf("errors.Is 应当匹配 %v，实际: %v", item.sentinel, err)
			}
		})
	}
}

// TestExternalDepthExceeded 自引用结构体链超过深度上限时返回哨兵错误。
func TestExternalDepthExceeded(t *testing.T) {
	m, err := mapper.New(mapper.CreateMap[extNodeDTO, extNode]())
	if err != nil {
		t.Fatalf("构建失败: %v", err)
	}

	head := &extNode{Value: 0}
	current := head

	for i := 0; i < 20; i++ {
		current.Next = &extNode{Value: i + 1}
		current = current.Next
	}

	if _, err := mapper.MapWith[extNodeDTO](m, head); !errors.Is(err, mapper.ErrDepthExceeded) {
		t.Fatalf("应返回 ErrDepthExceeded，实际: %v", err)
	}
}

// User 示例用的实体。
type User struct {
	ID       int
	Name     string
	Age      int32
	Password string
}

// UserDTO 示例用的传输对象。
type UserDTO struct {
	ID       int
	UserName string
	Age      int64
	Password string
}

// newExampleMapper 构建示例用的映射器实例。
func newExampleMapper() *mapper.Mapper {
	m, err := mapper.New(
		mapper.CreateMap[UserDTO, User]().
			MapFrom("UserName", "Name").
			Ignore("Password"),
	)
	if err != nil {
		panic(err)
	}

	return m
}

// Example_newMapper 构建独立实例并执行映射。
func Example_newMapper() {
	m := newExampleMapper()

	dto, err := mapper.MapWith[UserDTO](m, User{
		ID:       1,
		Name:     "Tom",
		Age:      25,
		Password: "secret",
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(dto.ID, dto.UserName, dto.Age, dto.Password == "")
	// Output: 1 Tom 25 true
}

// Example_mapListWith 批量转换切片，nil 与空切片都返回空切片。
func Example_mapListWith() {
	m := newExampleMapper()

	dtos, err := mapper.MapListWith[UserDTO](m, []User{
		{ID: 1, Name: "Tom", Age: 25},
		{ID: 2, Name: "Jerry", Age: 30},
	})
	if err != nil {
		panic(err)
	}

	for _, dto := range dtos {
		fmt.Println(dto.ID, dto.UserName)
	}

	empty, err := mapper.MapListWith[UserDTO](m, []User(nil))
	if err != nil {
		panic(err)
	}

	fmt.Println(empty == nil, len(empty))
	// Output:
	// 1 Tom
	// 2 Jerry
	// false 0
}

// Example_mapTo 把源对象写入调用方提供的目标对象。
func Example_mapTo() {
	m := newExampleMapper()

	var dto UserDTO
	if err := m.MapTo(&dto, User{ID: 1, Name: "Tom", Age: 25}); err != nil {
		panic(err)
	}

	fmt.Println(dto.ID, dto.UserName, dto.Age)
	// Output: 1 Tom 25
}

// Example_customConverter 使用 ForMember 自定义字段转换。
func Example_customConverter() {
	m, err := mapper.New(
		mapper.CreateMap[UserDTO, User]().
			MapFrom("UserName", "Name").
			ForMember("Age", mapper.Convert(func(u User) (int64, error) {
				return int64(u.Age) * 2, nil
			})),
	)
	if err != nil {
		panic(err)
	}

	dto, err := mapper.MapWith[UserDTO](m, User{ID: 1, Name: "Tom", Age: 25})
	if err != nil {
		panic(err)
	}

	fmt.Println(dto.UserName, dto.Age)
	// Output: Tom 50
}

// Example_report 输出诊断报告，排查字段为什么没有映射上。
func Example_report() {
	m := newExampleMapper()

	fmt.Print(m.Report())
	// Output:
	// mapper report: 1 mapping(s)
	//
	// mapper_test.User -> mapper_test.UserDTO
	//   mapped      ID                   <- ID
	//   mapped      UserName             <- Name
	//   mapped      Age                  <- Age  (转换 int32 -> int64)
	//   ignored     Password              (已通过 Ignore 忽略)
}
