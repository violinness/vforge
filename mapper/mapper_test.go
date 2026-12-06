package mapper

import "testing"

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

// 独立映射配置
func userMappingConfig() *Mapping[UserDestination, UserSource] {
	return CreateMap[UserDestination, UserSource]().
		MapFrom("UserName", "Name").
		MapFrom("Age", "Age")
}

func TestMapper(t *testing.T) {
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
