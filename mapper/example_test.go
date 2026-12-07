package mapper_test

import (
	"fmt"

	"github.com/violinness/vforge/mapper"
)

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

// ExampleNew 构建独立实例并执行映射。
func ExampleNew() {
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

// ExampleMapListWith 批量转换切片，nil 与空切片都返回空切片。
func ExampleMapListWith() {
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

// ExampleMapper_MapTo 把源对象写入调用方提供的目标对象。
func ExampleMapper_MapTo() {
	m := newExampleMapper()

	var dto UserDTO
	if err := m.MapTo(&dto, User{ID: 1, Name: "Tom", Age: 25}); err != nil {
		panic(err)
	}

	fmt.Println(dto.ID, dto.UserName, dto.Age)
	// Output: 1 Tom 25
}

// ExampleCreateMap 使用 ForMember 自定义字段转换。
func ExampleCreateMap() {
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

// ExampleMapper_Report 输出诊断报告，排查字段为什么没有映射上。
func ExampleMapper_Report() {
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
