package mapper

import (
	"fmt"
	"testing"
)

// 源结构体
type UserSource struct {
	Name string
	Age  int
}

// 目标结构体
type UserDestination struct {
	UserName string
	Age      int
}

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

// resetRegistry 重置全局 Registry，供各测试独立初始化。
func resetRegistry() {
	registry.Store(nil)
}

// 独立映射配置
func userMappingConfig() *Mapping[UserDestination, UserSource] {
	return CreateMap[UserDestination, UserSource]().
		MapFrom("UserName", "Name").
		MapFrom("Age", "Age")
}

// accountMappingConfig 带 ForMember 的映射配置。
func accountMappingConfig() *Mapping[AccountDestination, AccountSource] {
	return CreateMap[AccountDestination, AccountSource]().
		MapFrom("UserName", "Name").
		ForMember("Label", Convert(func(source AccountSource) (string, error) {
			return fmt.Sprintf("%s#%d", source.Name, source.Status), nil
		}))
}

func TestMapper(t *testing.T) {
	resetRegistry()

	// 1. 初始化映射配置
	err := Initialize(
		userMappingConfig(),
	)
	if err != nil {
		t.Fatalf("初始化失败: %v", err)
	}

	// 2. 准备源数据
	source := UserSource{
		Name: "Tom",
		Age:  25,
	}

	// 3. 执行映射
	result, err := Map[UserDestination, UserSource](source)
	if err != nil {
		t.Fatalf("映射失败: %v", err)
	}

	// 4. 验证结果
	if result.UserName != "Tom" || result.Age != 25 {
		t.Fatalf("映射结果错误: %+v", result)
	}

	t.Logf("映射成功: %+v", result)
}

func TestMapPointerSource(t *testing.T) {
	resetRegistry()

	if err := Initialize(userMappingConfig()); err != nil {
		t.Fatalf("初始化失败: %v", err)
	}

	source := &UserSource{Name: "Tom", Age: 25}

	result, err := Map[UserDestination](source)
	if err != nil {
		t.Fatalf("指针源映射失败: %v", err)
	}

	if result.UserName != "Tom" || result.Age != 25 {
		t.Fatalf("映射结果错误: %+v", result)
	}
}

func TestMapNilPointerSource(t *testing.T) {
	resetRegistry()

	if err := Initialize(userMappingConfig()); err != nil {
		t.Fatalf("初始化失败: %v", err)
	}

	var source *UserSource

	result, err := Map[UserDestination](source)
	if err != nil {
		t.Fatalf("nil 指针源不应报错: %v", err)
	}

	if result != (UserDestination{}) {
		t.Fatalf("nil 指针源应返回零值: %+v", result)
	}
}

func TestMapPointerDestination(t *testing.T) {
	resetRegistry()

	if err := Initialize(userMappingConfig()); err != nil {
		t.Fatalf("初始化失败: %v", err)
	}

	result, err := Map[*UserDestination](UserSource{Name: "Tom", Age: 25})
	if err != nil {
		t.Fatalf("指针目标映射失败: %v", err)
	}

	if result == nil {
		t.Fatal("指针目标应自动分配")
	}

	if result.UserName != "Tom" || result.Age != 25 {
		t.Fatalf("映射结果错误: %+v", result)
	}
}

func TestMapNilPointerDestination(t *testing.T) {
	resetRegistry()

	if err := Initialize(userMappingConfig()); err != nil {
		t.Fatalf("初始化失败: %v", err)
	}

	var source *UserSource

	result, err := Map[*UserDestination](source)
	if err != nil {
		t.Fatalf("nil 指针源不应报错: %v", err)
	}

	if result != nil {
		t.Fatalf("nil 指针源应返回 nil 目标: %+v", result)
	}
}

func TestMapList(t *testing.T) {
	resetRegistry()

	if err := Initialize(userMappingConfig()); err != nil {
		t.Fatalf("初始化失败: %v", err)
	}

	sources := []UserSource{
		{Name: "Tom", Age: 25},
		{Name: "Jerry", Age: 30},
	}

	result, err := MapList[UserDestination](sources)
	if err != nil {
		t.Fatalf("切片映射失败: %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("切片长度错误: %d", len(result))
	}

	if result[0].UserName != "Tom" || result[1].UserName != "Jerry" {
		t.Fatalf("切片映射结果错误: %+v", result)
	}
}

func TestMapListPointerElements(t *testing.T) {
	resetRegistry()

	if err := Initialize(userMappingConfig()); err != nil {
		t.Fatalf("初始化失败: %v", err)
	}

	sources := []*UserSource{
		{Name: "Tom", Age: 25},
		nil,
	}

	result, err := MapList[UserDestination](sources)
	if err != nil {
		t.Fatalf("指针切片映射失败: %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("切片长度错误: %d", len(result))
	}

	if result[0].UserName != "Tom" {
		t.Fatalf("切片映射结果错误: %+v", result)
	}

	if result[1] != (UserDestination{}) {
		t.Fatalf("nil 元素应映射为零值: %+v", result[1])
	}
}

func TestMapListNilAndEmpty(t *testing.T) {
	resetRegistry()

	if err := Initialize(userMappingConfig()); err != nil {
		t.Fatalf("初始化失败: %v", err)
	}

	nilResult, err := MapList[UserDestination]([]UserSource(nil))
	if err != nil {
		t.Fatalf("nil 切片不应报错: %v", err)
	}

	if nilResult != nil {
		t.Fatalf("nil 切片应返回 nil: %+v", nilResult)
	}

	emptyResult, err := MapList[UserDestination]([]UserSource{})
	if err != nil {
		t.Fatalf("空切片不应报错: %v", err)
	}

	if emptyResult == nil || len(emptyResult) != 0 {
		t.Fatalf("空切片应返回空切片: %+v", emptyResult)
	}
}

func TestForMemberWithPointerSource(t *testing.T) {
	resetRegistry()

	if err := Initialize(accountMappingConfig()); err != nil {
		t.Fatalf("初始化失败: %v", err)
	}

	result, err := Map[AccountDestination](&AccountSource{Name: "Tom", Status: 3})
	if err != nil {
		t.Fatalf("ForMember 指针源映射失败: %v", err)
	}

	if result.UserName != "Tom" || result.Label != "Tom#3" {
		t.Fatalf("映射结果错误: %+v", result)
	}
}

func TestRegisterPointerTypes(t *testing.T) {
	resetRegistry()

	// 注册时用指针类型，调用时既可以传值也可以传指针。
	config := CreateMap[*AccountDestination, *AccountSource]().
		MapFrom("UserName", "Name").
		ForMember("Label", Convert(func(source *AccountSource) (string, error) {
			return fmt.Sprintf("%s#%d", source.Name, source.Status), nil
		}))

	if err := Initialize(config); err != nil {
		t.Fatalf("指针类型注册失败: %v", err)
	}

	fromPointer, err := Map[*AccountDestination](&AccountSource{Name: "Tom", Status: 1})
	if err != nil {
		t.Fatalf("指针源映射失败: %v", err)
	}

	if fromPointer == nil || fromPointer.Label != "Tom#1" {
		t.Fatalf("映射结果错误: %+v", fromPointer)
	}

	fromValue, err := Map[*AccountDestination](AccountSource{Name: "Jerry", Status: 2})
	if err != nil {
		t.Fatalf("值源映射失败: %v", err)
	}

	if fromValue == nil || fromValue.Label != "Jerry#2" {
		t.Fatalf("映射结果错误: %+v", fromValue)
	}
}

func TestForMemberTypeMismatchAtInitialize(t *testing.T) {
	resetRegistry()

	// 转换器声明返回 int，但目标字段 Label 是 string。
	config := CreateMap[AccountDestination, AccountSource]().
		ForMember("Label", Convert(func(source AccountSource) (int, error) {
			return source.Status, nil
		}))

	err := Initialize(config)
	if err == nil {
		t.Fatal("返回值类型不兼容应在初始化期报错")
	}

	t.Logf("初始化期报错: %v", err)
}

func TestForMemberAnySkipsValidation(t *testing.T) {
	resetRegistry()

	config := CreateMap[AccountDestination, AccountSource]().
		ForMemberAny("Label", func(source AccountSource) (any, error) {
			return fmt.Sprintf("%s#%d", source.Name, source.Status), nil
		})

	if err := Initialize(config); err != nil {
		t.Fatalf("ForMemberAny 初始化失败: %v", err)
	}

	result, err := Map[AccountDestination](AccountSource{Name: "Tom", Status: 3})
	if err != nil {
		t.Fatalf("映射失败: %v", err)
	}

	if result.Label != "Tom#3" {
		t.Fatalf("映射结果错误: %+v", result)
	}
}

// OrderStatus 命名类型，用于验证命名类型与底层类型的互转。
type OrderStatus int

// ConvertSource 隐式转换测试源结构体。
type ConvertSource struct {
	Age     int32
	Status  OrderStatus
	Score   float32
	Enabled bool
	Title   string
}

// ConvertDestination 隐式转换测试目标结构体。
type ConvertDestination struct {
	Age     int64
	Status  int
	Score   float64
	Enabled bool
	Title   string
}

// BlockedDestination 用于验证跨族转换被拒绝。
type BlockedDestination struct {
	Age string
}

func TestImplicitConversion(t *testing.T) {
	resetRegistry()

	if err := Initialize(CreateMap[ConvertDestination, ConvertSource]()); err != nil {
		t.Fatalf("初始化失败: %v", err)
	}

	result, err := Map[ConvertDestination](ConvertSource{
		Age:     25,
		Status:  OrderStatus(3),
		Score:   98.5,
		Enabled: true,
		Title:   "Tom",
	})
	if err != nil {
		t.Fatalf("映射失败: %v", err)
	}

	if result.Age != 25 || result.Status != 3 ||
		result.Score != 98.5 || !result.Enabled || result.Title != "Tom" {
		t.Fatalf("映射结果错误: %+v", result)
	}
}

func TestImplicitConversionBlocked(t *testing.T) {
	resetRegistry()

	// int32 -> string 属于跨族转换，应在初始化期被拒绝。
	err := Initialize(CreateMap[BlockedDestination, ConvertSource]())
	if err == nil {
		t.Fatal("跨族转换应在初始化期报错")
	}

	t.Logf("初始化期报错: %v", err)
}

func TestConverterImplicitConversion(t *testing.T) {
	resetRegistry()

	// 转换器声明返回 int32，目标字段是 int64，应通过同族转换完成赋值。
	config := CreateMap[ConvertDestination, ConvertSource]().
		ForMember("Age", Convert(func(source ConvertSource) (int32, error) {
			return source.Age * 2, nil
		}))

	if err := Initialize(config); err != nil {
		t.Fatalf("初始化失败: %v", err)
	}

	result, err := Map[ConvertDestination](ConvertSource{Age: 10})
	if err != nil {
		t.Fatalf("映射失败: %v", err)
	}

	if result.Age != 20 {
		t.Fatalf("映射结果错误: %+v", result)
	}
}

func TestConverterCrossFamilyBlocked(t *testing.T) {
	resetRegistry()

	// 转换器声明返回 int，目标字段是 string，应在初始化期被拒绝。
	config := CreateMap[ConvertDestination, ConvertSource]().
		ForMember("Title", Convert(func(source ConvertSource) (int, error) {
			return int(source.Age), nil
		}))

	if err := Initialize(config); err == nil {
		t.Fatal("跨族转换应在初始化期报错")
	} else {
		t.Logf("初始化期报错: %v", err)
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

func deptMappingConfig() *Mapping[DeptDTO, Dept] {
	return CreateMap[DeptDTO, Dept]().MapFrom("DeptName", "Name")
}

func TestNestedStructMapping(t *testing.T) {
	resetRegistry()

	err := Initialize(
		deptMappingConfig(),
		CreateMap[EmployeeDTO, Employee](),
	)
	if err != nil {
		t.Fatalf("初始化失败: %v", err)
	}

	result, err := Map[EmployeeDTO](Employee{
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
	resetRegistry()

	err := Initialize(
		deptMappingConfig(),
		CreateMap[LeaderDTO, Leader](),
	)
	if err != nil {
		t.Fatalf("初始化失败: %v", err)
	}

	result, err := Map[LeaderDTO](Leader{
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
	nilResult, err := Map[LeaderDTO](Leader{ID: 2})
	if err != nil {
		t.Fatalf("nil 嵌套指针不应报错: %v", err)
	}

	if nilResult.Dept != nil {
		t.Fatalf("nil 嵌套指针应保持 nil: %+v", nilResult)
	}
}

func TestNestedMappingMissingConfig(t *testing.T) {
	resetRegistry()

	// 只注册外层，缺少 Dept -> DeptDTO 的配置。
	err := Initialize(CreateMap[EmployeeDTO, Employee]())
	if err == nil {
		t.Fatal("缺少嵌套配置应在初始化期报错")
	}

	t.Logf("初始化期报错: %v", err)
}

func TestNestedMappingUnregisteredType(t *testing.T) {
	resetRegistry()

	// 目标字段是结构体但源字段不是结构体，应在初始化期被拒绝。
	type BadSource struct {
		Dept string
	}
	type BadDestination struct {
		Dept DeptDTO
	}

	if err := Initialize(CreateMap[BadDestination, BadSource]()); err == nil {
		t.Fatal("类型不兼容应在初始化期报错")
	} else {
		t.Logf("初始化期报错: %v", err)
	}
}
