package mapper_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/violinness/vforge/mapper"
)

// losslessNumericWhitelist 允许自动映射的 33 条无损转换（不含同类型）。
var losslessNumericWhitelist = map[string][]string{
	"int8":    {"int", "int16", "int32", "int64", "float32", "float64"},
	"int16":   {"int", "int32", "int64", "float32", "float64"},
	"int32":   {"int", "int64", "float64"},
	"int":     {"int64"},
	"int64":   {"int"},
	"uint8":   {"uint", "uint16", "uint32", "uint64", "float32", "float64"},
	"uint16":  {"uint", "uint32", "uint64", "float32", "float64"},
	"uint32":  {"uint", "uint64", "float64"},
	"uint":    {"uint64"},
	"uint64":  {"uint"},
	"float32": {"float64"},
}

// TestNumericConversionMatrix 通过公开 API 校验全部 12×12 数值组合。
func TestNumericConversionMatrix(t *testing.T) {
	allowed := 0
	allowed += testNumericDestinations[int](t)
	allowed += testNumericDestinations[int8](t)
	allowed += testNumericDestinations[int16](t)
	allowed += testNumericDestinations[int32](t)
	allowed += testNumericDestinations[int64](t)
	allowed += testNumericDestinations[uint](t)
	allowed += testNumericDestinations[uint8](t)
	allowed += testNumericDestinations[uint16](t)
	allowed += testNumericDestinations[uint32](t)
	allowed += testNumericDestinations[uint64](t)
	allowed += testNumericDestinations[float32](t)
	allowed += testNumericDestinations[float64](t)

	// 12 种同类型 + 33 条无损 = 45。
	const wantAllowed = 45
	if allowed != wantAllowed {
		t.Fatalf("允许组合数 = %d，期望 %d", allowed, wantAllowed)
	}
}

func testNumericDestinations[S any](t *testing.T) int {
	t.Helper()

	allowed := 0
	allowed += testNumericConversion[S, int](t)
	allowed += testNumericConversion[S, int8](t)
	allowed += testNumericConversion[S, int16](t)
	allowed += testNumericConversion[S, int32](t)
	allowed += testNumericConversion[S, int64](t)
	allowed += testNumericConversion[S, uint](t)
	allowed += testNumericConversion[S, uint8](t)
	allowed += testNumericConversion[S, uint16](t)
	allowed += testNumericConversion[S, uint32](t)
	allowed += testNumericConversion[S, uint64](t)
	allowed += testNumericConversion[S, float32](t)
	allowed += testNumericConversion[S, float64](t)
	return allowed
}

func testNumericConversion[S, D any](t *testing.T) int {
	t.Helper()

	type source struct{ Value S }
	type destination struct{ Value D }

	from := reflect.TypeFor[S]().String()
	to := reflect.TypeFor[D]().String()
	want := from == to || slices.Contains(losslessNumericWhitelist[from], to)

	_, err := mapper.New(mapper.CreateMap[destination, source]())
	if want {
		if err != nil {
			t.Fatalf("%s -> %s 应允许隐式转换，实际: %v", from, to, err)
		}
		return 1
	}
	if !errors.Is(err, mapper.ErrIncompatibleType) {
		t.Fatalf("%s -> %s 应返回 ErrIncompatibleType，实际: %v", from, to, err)
	}
	return 0
}

// 有损转换测试用的结构体对。
type (
	narrowSource  struct{ Value int64 }
	narrowDest    struct{ Value int8 }
	signSource    struct{ Value int }
	signDest      struct{ Value uint }
	floatSource   struct{ Value float64 }
	intDest       struct{ Value int }
	preciseSource struct{ Value int64 }
	float32Dest   struct{ Value float32 }
	float64Source struct{ Value float64 }
)

// TestLossyConversionRejected 有损转换必须在初始化期报错，并提示显式转换。
func TestLossyConversionRejected(t *testing.T) {
	cases := []struct {
		name  string
		build func() error
	}{
		{
			name: "窄化 int64 -> int8",
			build: func() error {
				_, err := mapper.New(mapper.CreateMap[narrowDest, narrowSource]())
				return err
			},
		},
		{
			name: "符号互转 int -> uint",
			build: func() error {
				_, err := mapper.New(mapper.CreateMap[signDest, signSource]())
				return err
			},
		},
		{
			name: "浮点转整数 float64 -> int",
			build: func() error {
				_, err := mapper.New(mapper.CreateMap[intDest, floatSource]())
				return err
			},
		},
		{
			name: "精度损失 int64 -> float32",
			build: func() error {
				_, err := mapper.New(mapper.CreateMap[float32Dest, preciseSource]())
				return err
			},
		},
		{
			name: "精度损失 float64 -> float32",
			build: func() error {
				_, err := mapper.New(mapper.CreateMap[float32Dest, float64Source]())
				return err
			},
		},
	}

	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			err := item.build()
			if !errors.Is(err, mapper.ErrIncompatibleType) {
				t.Fatalf("期望 ErrIncompatibleType，实际: %v", err)
			}

			if !strings.Contains(err.Error(), "ForMember") {
				t.Fatalf("错误信息应提示用 ForMember 显式转换，实际: %v", err)
			}
		})
	}
}

// TestLossyConversionRejectedOnInitialize 默认实例同样在 Initialize 期拒绝。
func TestLossyConversionRejectedOnInitialize(t *testing.T) {
	err := mapper.Initialize(mapper.CreateMap[narrowDest, narrowSource]())
	if !errors.Is(err, mapper.ErrIncompatibleType) {
		t.Fatalf("期望 ErrIncompatibleType，实际: %v", err)
	}

	if mapper.Default() != nil {
		t.Fatal("初始化失败后默认实例不应被提交")
	}
}

// TestLossyConversionViaForMember 有损转换由调用方显式接管，
// 并可在转换函数里做范围校验。
func TestLossyConversionViaForMember(t *testing.T) {
	mapping := mapper.CreateMap[narrowDest, narrowSource]().
		ForMember("Value", mapper.Convert(func(s narrowSource) (int8, error) {
			if s.Value > 127 || s.Value < -128 {
				return 0, fmt.Errorf("值 %d 超出 int8 范围", s.Value)
			}

			return int8(s.Value), nil
		}))

	m, err := mapper.New(mapping)
	if err != nil {
		t.Fatalf("显式转换的映射配置应初始化成功: %v", err)
	}

	result, err := mapper.MapWith[narrowDest](m, narrowSource{Value: 100})
	if err != nil {
		t.Fatalf("映射失败: %v", err)
	}

	if result.Value != 100 {
		t.Fatalf("映射结果错误: %v", result.Value)
	}

	if _, err := mapper.MapWith[narrowDest](m, narrowSource{Value: 300}); err == nil {
		t.Fatal("超出范围的值应返回错误")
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
	m := newTestMapper(t, mapper.CreateMap[ConvertDestination, ConvertSource]())

	result, err := mapper.MapWith[ConvertDestination](m, ConvertSource{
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
	// int32 -> string 属于跨族转换，应在初始化期被拒绝。
	_, err := mapper.New(mapper.CreateMap[BlockedDestination, ConvertSource]())
	if err == nil {
		t.Fatal("跨族转换应在初始化期报错")
	}

	t.Logf("初始化期报错: %v", err)
}

func TestConverterImplicitConversion(t *testing.T) {
	// 转换器声明返回 int32，目标字段是 int64，应通过同族转换完成赋值。
	config := mapper.CreateMap[ConvertDestination, ConvertSource]().
		ForMember("Age", mapper.Convert(func(source ConvertSource) (int32, error) {
			return source.Age * 2, nil
		}))

	m := newTestMapper(t, config)

	result, err := mapper.MapWith[ConvertDestination](m, ConvertSource{Age: 10})
	if err != nil {
		t.Fatalf("映射失败: %v", err)
	}

	if result.Age != 20 {
		t.Fatalf("映射结果错误: %+v", result)
	}
}

func TestConverterCrossFamilyBlocked(t *testing.T) {
	// 转换器声明返回 int，目标字段是 string，应在初始化期被拒绝。
	config := mapper.CreateMap[ConvertDestination, ConvertSource]().
		ForMember("Title", mapper.Convert(func(source ConvertSource) (int, error) {
			return int(source.Age), nil
		}))

	if _, err := mapper.New(config); err == nil {
		t.Fatal("跨族转换应在初始化期报错")
	} else {
		t.Logf("初始化期报错: %v", err)
	}
}
