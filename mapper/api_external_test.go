package mapper_test

import (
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
