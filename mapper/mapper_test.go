package mapper

import (
	"fmt"
	"strings"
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

// resetRegistry 重置包级默认实例，供各测试独立初始化。
func resetRegistry() {
	defaultMapper.Store(nil)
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
	result, err := Map[UserDestination](source)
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

	if nilResult == nil || len(nilResult) != 0 {
		t.Fatalf("nil 切片应返回空切片: %+v", nilResult)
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

func TestNewInstanceIsolation(t *testing.T) {
	// 不依赖默认实例，两个实例可以持有不同配置。
	first, err := New(userMappingConfig())
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	second, err := New(CreateMap[AccountDestination, AccountSource]().
		MapFrom("UserName", "Name"))
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	// first 只认识 UserSource -> UserDestination。
	if _, err := MapWith[UserDestination](first, UserSource{Name: "Tom", Age: 25}); err != nil {
		t.Fatalf("first 实例映射失败: %v", err)
	}

	if _, err := MapWith[AccountDestination](first, AccountSource{Name: "Tom"}); err == nil {
		t.Fatal("first 实例不应认识 AccountSource")
	}

	// second 只认识 AccountSource -> AccountDestination。
	result, err := MapWith[AccountDestination](second, AccountSource{Name: "Jerry"})
	if err != nil {
		t.Fatalf("second 实例映射失败: %v", err)
	}

	if result.UserName != "Jerry" {
		t.Fatalf("映射结果错误: %+v", result)
	}

	// 默认实例仍未初始化。
	if Default() != nil {
		t.Fatal("构建实例不应影响默认实例")
	}

	if _, err := Map[UserDestination](UserSource{Name: "Tom"}); err == nil {
		t.Fatal("默认实例未初始化时应报错")
	}
}

func TestNewReturnsErrorOnInvalidConfig(t *testing.T) {
	// 配置非法时不应产生可用实例。
	m, err := New(CreateMap[UserDestination, UserSource]().MapFrom("NotExist", "Name"))
	if err == nil {
		t.Fatal("非法配置应报错")
	}

	if m != nil {
		t.Fatal("失败时不应返回实例")
	}
}

func TestMapTo(t *testing.T) {
	resetRegistry()

	m, err := New(userMappingConfig())
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	var dto UserDestination

	if err := m.MapTo(&dto, UserSource{Name: "Tom", Age: 25}); err != nil {
		t.Fatalf("MapTo 失败: %v", err)
	}

	if dto.UserName != "Tom" || dto.Age != 25 {
		t.Fatalf("映射结果错误: %+v", dto)
	}

	// 目标必须是非 nil 指针。
	if err := m.MapTo(dto, UserSource{Name: "Tom"}); err == nil {
		t.Fatal("非指针目标应报错")
	}

	var nilPointer *UserDestination
	if err := m.MapTo(nilPointer, UserSource{Name: "Tom"}); err == nil {
		t.Fatal("nil 指针目标应报错")
	}
}

func TestMapToNilSourceKeepsDestination(t *testing.T) {
	resetRegistry()

	m, err := New(userMappingConfig())
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	dto := UserDestination{UserName: "keep", Age: 1}

	var source *UserSource
	if err := m.MapTo(&dto, source); err != nil {
		t.Fatalf("nil 源不应报错: %v", err)
	}

	if dto.UserName != "keep" || dto.Age != 1 {
		t.Fatalf("nil 源应保持目标不变: %+v", dto)
	}
}

// ReportSource 诊断报告测试源结构体。
type ReportSource struct {
	ID     int
	Name   string
	Status int32
	Dept   Dept
	Extra  string
}

// ReportDestination 诊断报告测试目标结构体。
type ReportDestination struct {
	ID        int
	UserName  string
	Status    int64
	Dept      DeptDTO
	Secret    string
	CreatedAt string
	hidden    string
}

func TestMappingsInfo(t *testing.T) {
	resetRegistry()

	m, err := New(
		deptMappingConfig(),
		CreateMap[ReportDestination, ReportSource]().
			MapFrom("UserName", "Name").
			ForMember("Status", Convert(func(source ReportSource) (int32, error) {
				return source.Status, nil
			})).
			Ignore("Secret"),
	)
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	infos := m.Mappings()
	if len(infos) != 2 {
		t.Fatalf("应有 2 条映射配置: %d", len(infos))
	}

	var target *MappingInfo

	for i := range infos {
		if infos[i].Destination == "mapper.ReportDestination" {
			target = &infos[i]
		}
	}

	if target == nil {
		t.Fatal("未找到 ReportDestination 的映射信息")
	}

	kinds := make(map[string]FieldKind, len(target.Fields))
	for _, field := range target.Fields {
		kinds[field.Destination] = field.Kind
	}

	expect := map[string]FieldKind{
		"ID":        FieldMapped,
		"UserName":  FieldMapped,
		"Status":    FieldCustom,
		"Dept":      FieldNested,
		"Secret":    FieldIgnored,
		"CreatedAt": FieldUnmapped,
		"hidden":    FieldUnexported,
	}

	for name, want := range expect {
		if kinds[name] != want {
			t.Fatalf("字段 %s 应为 %s，实际 %s", name, want, kinds[name])
		}
	}

	// MapFrom 记录的源字段名。
	for _, field := range target.Fields {
		if field.Destination == "UserName" && field.Source != "Name" {
			t.Fatalf("UserName 应来自 Name，实际 %s", field.Source)
		}
	}
}

func TestReportText(t *testing.T) {
	resetRegistry()

	m, err := New(
		deptMappingConfig(),
		CreateMap[ReportDestination, ReportSource]().MapFrom("UserName", "Name"),
	)
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	report := m.Report()

	for _, want := range []string{
		"mapper report: 2 mapping(s)",
		"mapper.ReportSource -> mapper.ReportDestination",
		"mapped",
		"unmapped",
		"unexported",
		"nested",
		"<- Name",
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("报告应包含 %q:\n%s", want, report)
		}
	}

	t.Logf("\n%s", report)
}

func TestReportNotInitialized(t *testing.T) {
	resetRegistry()

	if report := Report(); report != "mapper: not initialized" {
		t.Fatalf("未初始化时应返回提示: %s", report)
	}

	if infos := Mappings(); infos != nil {
		t.Fatalf("未初始化时应返回 nil: %+v", infos)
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

// PascalSource PascalCase 源字段名。
type PascalSource struct {
	ID       int
	UserName string
}

// SnakeDestination 带下划线的导出目标字段名。
type SnakeDestination struct {
	ID        int
	User_Name string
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

func TestNamingSnakeToPascal(t *testing.T) {
	resetRegistry()

	m, err := New(CreateMap[PascalDestination, SnakeSource]().
		WithNaming(NamingSnakeToPascal))
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	result, err := MapWith[PascalDestination](m, SnakeSource{
		ID:        1,
		User_Name: "Tom",
		Dept_Name: "研发",
	})
	if err != nil {
		t.Fatalf("映射失败: %v", err)
	}

	if result.ID != 1 || result.UserName != "Tom" || result.DeptName != "研发" {
		t.Fatalf("映射结果错误: %+v", result)
	}
}

func TestNamingPascalToSnake(t *testing.T) {
	resetRegistry()

	m, err := New(CreateMap[SnakeDestination, PascalSource]().
		WithNaming(NamingPascalToSnake))
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	result, err := MapWith[SnakeDestination](m, PascalSource{ID: 1, UserName: "Tom"})
	if err != nil {
		t.Fatalf("映射失败: %v", err)
	}

	if result.ID != 1 || result.User_Name != "Tom" {
		t.Fatalf("映射结果错误: %+v", result)
	}
}

func TestCustomNameConverter(t *testing.T) {
	resetRegistry()

	// 去掉 F_ 前缀。
	m, err := New(CreateMap[PrefixDestination, PrefixSource]().
		WithNameConverter(func(sourceFieldName string) string {
			return strings.TrimPrefix(sourceFieldName, "F_")
		}))
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	result, err := MapWith[PrefixDestination](m, PrefixSource{F_ID: 1, F_UserName: "Tom"})
	if err != nil {
		t.Fatalf("映射失败: %v", err)
	}

	if result.ID != 1 || result.UserName != "Tom" {
		t.Fatalf("映射结果错误: %+v", result)
	}
}

func TestNamingPrecedence(t *testing.T) {
	resetRegistry()

	// MapFrom 优先于命名约定；同名字段优先于约定。
	m, err := New(CreateMap[PascalDestination, SnakeSource]().
		WithNaming(NamingSnakeToPascal).
		MapFrom("DeptName", "User_Name"))
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	result, err := MapWith[PascalDestination](m, SnakeSource{
		ID:        1,
		User_Name: "Tom",
		Dept_Name: "研发",
	})
	if err != nil {
		t.Fatalf("映射失败: %v", err)
	}

	// DeptName 来自显式指定的 User_Name，而不是约定匹配到的 Dept_Name。
	if result.DeptName != "Tom" {
		t.Fatalf("MapFrom 应优先于命名约定: %+v", result)
	}
}

func TestNamingTypeMismatchAtInitialize(t *testing.T) {
	resetRegistry()

	// 约定匹配到的字段类型不兼容，应在初始化期报错。
	type mismatchSource struct {
		F_ID string
	}
	type mismatchDestination struct {
		ID int
	}

	_, err := New(CreateMap[mismatchDestination, mismatchSource]().
		WithNameConverter(func(sourceFieldName string) string {
			return strings.TrimPrefix(sourceFieldName, "F_")
		}))
	if err == nil {
		t.Fatal("类型不兼容应在初始化期报错")
	}

	t.Logf("初始化期报错: %v", err)
}

func TestNamingConverterFunctions(t *testing.T) {
	cases := map[string]string{
		"UserName":   "User_Name",
		"UserID":     "User_ID",
		"HTTPServer": "HTTP_Server",
		"ID":         "ID",
	}

	for input, want := range cases {
		if got := PascalToSnake(input); got != want {
			t.Fatalf("PascalToSnake(%s) = %s, want %s", input, got, want)
		}
	}

	snakeCases := map[string]string{
		"User_Name": "UserName",
		"User_ID":   "UserID",
		"ID":        "ID",
	}

	for input, want := range snakeCases {
		if got := SnakeToPascal(input); got != want {
			t.Fatalf("SnakeToPascal(%s) = %s, want %s", input, got, want)
		}
	}
}
