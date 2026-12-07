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
	registry.Lock()
	defer registry.Unlock()

	registry.mappings = make(map[mapKey]mappingConfig)
	registry.initialized = false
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
