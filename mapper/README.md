# vforge / mapper

Go 的结构体映射组件。按 [AutoMapper](https://automapper.org) 的思路重新实现，但没有隐式魔法：**所有映射规则在启动时校验并编译成字段计划，运行期只按下标赋值，不做字段名查找。**

- 初始化期一次性暴露所有配置错误，不拖到线上第一次请求
- 20 字段映射约 290 ns/op，比按字段名反射快约 7 倍
- 数值只自动放行 33 种无损组合，有损转换必须显式声明
- 无全局依赖、无代码生成、只用标准库

## 安装

```bash
go get github.com/violinness/vforge@v0.1.0
```

import 路径为 `github.com/violinness/vforge/mapper`。要求 Go 1.22 及以上。

## 快速开始

```go
package main

import (
	"fmt"
	"log"

	"github.com/violinness/vforge/mapper"
)

type User struct {
	Name   string
	Age    int32
	Status int
	Dept   *Dept
}

type Dept struct {
	ID   int64
	Name string
}

type UserDTO struct {
	UserName string
	Age      int64
	Status   int8
	Dept     *DeptDTO
}

type DeptDTO struct {
	ID       int64
	DeptName string
}

func main() {
	m, err := mapper.New(
		mapper.CreateMap[DeptDTO, Dept]().
			MapFrom("DeptName", "Name"),
		mapper.CreateMap[UserDTO, User]().
			MapFrom("UserName", "Name").
			ForMember("Status", mapper.Convert(func(u User) (int8, error) {
				return int8(u.Status), nil
			})),
	)
	if err != nil {
		log.Fatal(err)
	}

	dto, err := mapper.MapWith[UserDTO](m, User{
		Name:   "Tom",
		Age:    30,
		Status: 1,
		Dept:   &Dept{ID: 1, Name: "R&D"},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%+v %+v\n", dto, *dto.Dept)
}
```

批量与包级默认实例：

```go
// 使用指定实例
dtos, err := mapper.MapListWith[UserDTO](m, users)

// 或者在启动时初始化包级默认实例，之后直接用
mapper.Initialize(configs...)
dto, err := mapper.Map[UserDTO](user)
```

## 核心概念

| 阶段 | 入口 | 做什么 |
|---|---|---|
| 配置 | `CreateMap[D, S]()` | 只记账：`MapFrom` / `ForMember` / `Ignore` 写进几个 map，不碰数据 |
| 编译 | `New` / `Initialize` | 校验字段、导出性、类型、嵌套配置，编译出 `fieldPlan` 表并提交不可变快照 |
| 执行 | `Map` / `MapWith` / `MapList` / `MapTo` | 查表后按下标循环赋值，无锁读 |

`D` 是目标类型，`S` 是源类型——**目标在前**。

## 类型转换规则

自动放行：

- 同类型、可赋值、命名类型与其底层类型互转
- 数值族内部的 33 种无损组合，例如 `int8 → int64`、`int32 → float64`、`float32 → float64`

初始化期报 `ErrIncompatibleType`（需要显式接管）：

| 有损类型 | 例子 | 实际后果 |
|---|---|---|
| 窄化 | `int64 → int8` | `300` 变成 `44` |
| 符号互转 | `int32 → uint32` | `-1` 变成 `4294967295` |
| 浮点转整数 | `float64 → int` | 小数被截断，超范围溢出 |
| 精度损失 | `int64 → float64` | 超过 2^53 的低位被丢弃 |
| 降精度 | `float64 → float32` | 精度丢失，超范围变 `±Inf` |

显式转换可以带校验：

```go
mapper.CreateMap[UserDTO, User]().
	ForMember("Age", mapper.Convert(func(u User) (int8, error) {
		if u.Age < -128 || u.Age > 127 {
			return 0, fmt.Errorf("age %d 超出 int8 范围", u.Age)
		}
		return int8(u.Age), nil
	}))
```

## API 速查

| 需求 | 写法 |
|---|---|
| 声明一条映射 | `CreateMap[目标, 源]()` |
| 改字段名 | `.MapFrom("目标字段", "源字段")` |
| 自定义转换 | `.ForMember("字段", Convert(fn))` |
| 忽略字段 | `.Ignore("Field1", "Field2")` |
| 名称约定转换 | `.WithNameConverter(func(src string) string)` |
| 构建实例（推荐） | `mapper.New(configs...)` |
| 初始化默认实例 | `mapper.Initialize(configs...)` |
| 单值映射 | `Map[D](src)` / `MapWith[D](m, src)` |
| 批量映射 | `MapList[D](srcs)` / `MapListWith[D](m, srcs)` |
| 写入已存在的目标 | `m.MapTo(&dst, src)` |
| 诊断 | `m.Report()` / `m.Mappings()` |

## 多模块共享

每个业务模块导出自己的配置，由 bootstrap 聚合：

```go
func Mappings() []mapper.Config {
	return []mapper.Config{
		mapper.CreateMap[UserDTO, User]().MapFrom("UserName", "Name"),
	}
}

// main 里
all := append(user.Mappings(), order.Mappings()...)
m, err := mapper.New(all...)
```

## 已知边界

- 浅拷贝：指针、切片、map 字段直接赋值，源与目标共享底层数据
- 嵌套映射深度上限 16 层
- `Map[D](nil)` 无法推断源类型，需写全 `Map[D, *S](nil)`
- 目标字段在源中找不到时保持零值，不报错

## 兼容性

Go 1.22+。仅依赖标准库。

## 许可证

[Apache-2.0](LICENSE)
