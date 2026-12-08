package mapper_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/violinness/vforge/mapper"
)

// 源结构体（含自定义映射字段）
type AccountSource struct {
	Name   string
	Status int
}

// 目标结构体（含自定义映射字段）
type AccountDestination struct {
	UserName string
	Label    string
}

// accountMappingConfig 带 ForMember 的映射配置。
func accountMappingConfig() *mapper.Mapping[AccountDestination, AccountSource] {
	return mapper.CreateMap[AccountDestination, AccountSource]().
		MapFrom("UserName", "Name").
		ForMember("Label", mapper.Convert(func(source AccountSource) (string, error) {
			return fmt.Sprintf("%s#%d", source.Name, source.Status), nil
		}))
}

func TestForMemberWithPointerSource(t *testing.T) {
	m := newTestMapper(t, accountMappingConfig())

	result, err := mapper.MapWith[AccountDestination](m, &AccountSource{Name: "Tom", Status: 3})
	if err != nil {
		t.Fatalf("ForMember 指针源映射失败: %v", err)
	}

	if result.UserName != "Tom" || result.Label != "Tom#3" {
		t.Fatalf("映射结果错误: %+v", result)
	}
}

func TestRegisterPointerTypes(t *testing.T) {
	// 注册时用指针类型，调用时既可以传值也可以传指针。
	config := mapper.CreateMap[*AccountDestination, *AccountSource]().
		MapFrom("UserName", "Name").
		ForMember("Label", mapper.Convert(func(source *AccountSource) (string, error) {
			return fmt.Sprintf("%s#%d", source.Name, source.Status), nil
		}))

	m := newTestMapper(t, config)

	fromPointer, err := mapper.MapWith[*AccountDestination](m, &AccountSource{Name: "Tom", Status: 1})
	if err != nil {
		t.Fatalf("指针源映射失败: %v", err)
	}

	if fromPointer == nil || fromPointer.Label != "Tom#1" {
		t.Fatalf("映射结果错误: %+v", fromPointer)
	}

	fromValue, err := mapper.MapWith[*AccountDestination](m, AccountSource{Name: "Jerry", Status: 2})
	if err != nil {
		t.Fatalf("值源映射失败: %v", err)
	}

	if fromValue == nil || fromValue.Label != "Jerry#2" {
		t.Fatalf("映射结果错误: %+v", fromValue)
	}
}

func TestForMemberTypeMismatchAtInitialize(t *testing.T) {
	// 转换器声明返回 int，但目标字段 Label 是 string。
	config := mapper.CreateMap[AccountDestination, AccountSource]().
		ForMember("Label", mapper.Convert(func(source AccountSource) (int, error) {
			return source.Status, nil
		}))

	_, err := mapper.New(config)
	if err == nil {
		t.Fatal("返回值类型不兼容应在初始化期报错")
	}

	t.Logf("初始化期报错: %v", err)
}

func TestForMemberAnySkipsValidation(t *testing.T) {
	config := mapper.CreateMap[AccountDestination, AccountSource]().
		ForMemberAny("Label", func(source AccountSource) (any, error) {
			return fmt.Sprintf("%s#%d", source.Name, source.Status), nil
		})

	m := newTestMapper(t, config)

	result, err := mapper.MapWith[AccountDestination](m, AccountSource{Name: "Tom", Status: 3})
	if err != nil {
		t.Fatalf("映射失败: %v", err)
	}

	if result.Label != "Tom#3" {
		t.Fatalf("映射结果错误: %+v", result)
	}
}

// Dept 嵌套映射源结构体。
type Dept struct {
	ID   int
	Name string
}

// DeptDTO 嵌套映射目标结构体。
type DeptDTO struct {
	ID       int64
	DeptName string
}

// Employee 含嵌套结构体字段。
type Employee struct {
	ID   int
	Dept Dept
}

// EmployeeDTO 含嵌套结构体字段的目标。
type EmployeeDTO struct {
	ID   int
	Dept DeptDTO
}

// Leader 含嵌套指针字段。
type Leader struct {
	ID   int
	Dept *Dept
}

// LeaderDTO 含嵌套指针字段的目标。
type LeaderDTO struct {
	ID   int
	Dept *DeptDTO
}

func deptMappingConfig() *mapper.Mapping[DeptDTO, Dept] {
	return mapper.CreateMap[DeptDTO, Dept]().MapFrom("DeptName", "Name")
}

func TestNestedStructMapping(t *testing.T) {
	m := newTestMapper(t,
		deptMappingConfig(),
		mapper.CreateMap[EmployeeDTO, Employee](),
	)

	result, err := mapper.MapWith[EmployeeDTO](m, Employee{
		ID:   1,
		Dept: Dept{ID: 10, Name: "研发"},
	})
	if err != nil {
		t.Fatalf("嵌套映射失败: %v", err)
	}

	if result.ID != 1 || result.Dept.ID != 10 || result.Dept.DeptName != "研发" {
		t.Fatalf("嵌套映射结果错误: %+v", result)
	}
}

func TestNestedPointerMapping(t *testing.T) {
	m := newTestMapper(t,
		deptMappingConfig(),
		mapper.CreateMap[LeaderDTO, Leader](),
	)

	result, err := mapper.MapWith[LeaderDTO](m, Leader{
		ID:   1,
		Dept: &Dept{ID: 10, Name: "研发"},
	})
	if err != nil {
		t.Fatalf("嵌套指针映射失败: %v", err)
	}

	if result.Dept == nil || result.Dept.ID != 10 || result.Dept.DeptName != "研发" {
		t.Fatalf("嵌套指针映射结果错误: %+v", result)
	}

	// 源为 nil 指针时保持零值。
	nilResult, err := mapper.MapWith[LeaderDTO](m, Leader{ID: 2})
	if err != nil {
		t.Fatalf("nil 嵌套指针不应报错: %v", err)
	}

	if nilResult.Dept != nil {
		t.Fatalf("nil 嵌套指针应保持 nil: %+v", nilResult)
	}
}

func TestNestedMappingMissingConfig(t *testing.T) {
	// 只注册外层，缺少 Dept -> DeptDTO 的配置。
	_, err := mapper.New(mapper.CreateMap[EmployeeDTO, Employee]())
	if err == nil {
		t.Fatal("缺少嵌套配置应在初始化期报错")
	}

	t.Logf("初始化期报错: %v", err)
}

func TestNestedMappingUnregisteredType(t *testing.T) {
	// 目标字段是结构体但源字段不是结构体，应在初始化期被拒绝。
	type BadSource struct {
		Dept string
	}
	type BadDestination struct {
		Dept DeptDTO
	}

	if _, err := mapper.New(mapper.CreateMap[BadDestination, BadSource]()); err == nil {
		t.Fatal("类型不兼容应在初始化期报错")
	} else {
		t.Logf("初始化期报错: %v", err)
	}
}

// SnakeSource 带下划线的导出字段名。
type SnakeSource struct {
	ID        int
	User_Name string
	Dept_Name string
}

// PascalDestination PascalCase 目标字段名。
type PascalDestination struct {
	ID       int
	UserName string
	DeptName string
}

// PrefixSource 带前缀的源字段名。
type PrefixSource struct {
	F_ID       int
	F_UserName string
}

// PrefixDestination 去前缀后的目标字段名。
type PrefixDestination struct {
	ID       int
	UserName string
}

func TestCustomNameConverter(t *testing.T) {
	// 去掉 F_ 前缀。
	m, err := mapper.New(mapper.CreateMap[PrefixDestination, PrefixSource]().
		WithNameConverter(func(sourceFieldName string) string {
			return strings.TrimPrefix(sourceFieldName, "F_")
		}))
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	result, err := mapper.MapWith[PrefixDestination](m, PrefixSource{F_ID: 1, F_UserName: "Tom"})
	if err != nil {
		t.Fatalf("映射失败: %v", err)
	}

	if result.ID != 1 || result.UserName != "Tom" {
		t.Fatalf("映射结果错误: %+v", result)
	}
}

func TestNameConverterPrecedence(t *testing.T) {
	// MapFrom 优先于名称转换；同名字段优先于名称转换。
	m, err := mapper.New(mapper.CreateMap[PascalDestination, SnakeSource]().
		WithNameConverter(func(sourceFieldName string) string {
			return strings.ReplaceAll(sourceFieldName, "_", "")
		}).
		MapFrom("DeptName", "User_Name"))
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	result, err := mapper.MapWith[PascalDestination](m, SnakeSource{
		ID:        1,
		User_Name: "Tom",
		Dept_Name: "研发",
	})
	if err != nil {
		t.Fatalf("映射失败: %v", err)
	}

	// DeptName 来自显式指定的 User_Name，而不是转换匹配到的 Dept_Name。
	if result.DeptName != "Tom" {
		t.Fatalf("MapFrom 应优先于名称转换: %+v", result)
	}

	// UserName 由名称转换匹配到 User_Name。
	if result.UserName != "Tom" {
		t.Fatalf("名称转换应匹配 UserName: %+v", result)
	}
}

func TestNameConverterTypeMismatchAtInitialize(t *testing.T) {
	// 转换匹配到的字段类型不兼容，应在初始化期报错。
	type mismatchSource struct {
		F_ID string
	}
	type mismatchDestination struct {
		ID int
	}

	_, err := mapper.New(mapper.CreateMap[mismatchDestination, mismatchSource]().
		WithNameConverter(func(sourceFieldName string) string {
			return strings.TrimPrefix(sourceFieldName, "F_")
		}))
	if err == nil {
		t.Fatal("类型不兼容应在初始化期报错")
	}

	t.Logf("初始化期报错: %v", err)
}
