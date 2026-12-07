package mapper

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// 数值类型全集，用于穷举转换矩阵。
var numericTypes = []reflect.Type{
	reflect.TypeOf(int(0)),
	reflect.TypeOf(int8(0)),
	reflect.TypeOf(int16(0)),
	reflect.TypeOf(int32(0)),
	reflect.TypeOf(int64(0)),
	reflect.TypeOf(uint(0)),
	reflect.TypeOf(uint8(0)),
	reflect.TypeOf(uint16(0)),
	reflect.TypeOf(uint32(0)),
	reflect.TypeOf(uint64(0)),
	reflect.TypeOf(float32(0)),
	reflect.TypeOf(float64(0)),
}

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

// TestNumericConversionMatrix 穷举 12x12 数值组合，
// 校验只有同类型与白名单 33 条允许自动转换，其余全部拒绝。
func TestNumericConversionMatrix(t *testing.T) {
	allowed := 0

	for _, source := range numericTypes {
		for _, destination := range numericTypes {
			sourceName := source.String()
			destinationName := destination.String()

			want := sourceName == destinationName

			for _, item := range losslessNumericWhitelist[sourceName] {
				if item == destinationName {
					want = true
				}
			}

			got := canConvert(source, destination)
			if got != want {
				t.Fatalf(
					"canConvert(%s, %s) = %v，期望 %v",
					sourceName,
					destinationName,
					got,
					want,
				)
			}

			if got {
				allowed++
			}
		}
	}

	// 12 种同类型 + 33 条无损 = 45。
	const wantAllowed = 45

	if allowed != wantAllowed {
		t.Fatalf("允许组合数 = %d，期望 %d", allowed, wantAllowed)
	}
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
				_, err := New(CreateMap[narrowDest, narrowSource]())
				return err
			},
		},
		{
			name: "符号互转 int -> uint",
			build: func() error {
				_, err := New(CreateMap[signDest, signSource]())
				return err
			},
		},
		{
			name: "浮点转整数 float64 -> int",
			build: func() error {
				_, err := New(CreateMap[intDest, floatSource]())
				return err
			},
		},
		{
			name: "精度损失 int64 -> float32",
			build: func() error {
				_, err := New(CreateMap[float32Dest, preciseSource]())
				return err
			},
		},
		{
			name: "精度损失 float64 -> float32",
			build: func() error {
				_, err := New(CreateMap[float32Dest, float64Source]())
				return err
			},
		},
	}

	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			err := item.build()
			if !errors.Is(err, ErrIncompatibleType) {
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
	resetRegistry()
	t.Cleanup(resetRegistry)

	err := Initialize(CreateMap[narrowDest, narrowSource]())
	if !errors.Is(err, ErrIncompatibleType) {
		t.Fatalf("期望 ErrIncompatibleType，实际: %v", err)
	}

	if defaultMapper.Load() != nil {
		t.Fatal("初始化失败后默认实例不应被提交")
	}
}

// TestLossyConversionViaForMember 有损转换由调用方显式接管，
// 并可在转换函数里做范围校验。
func TestLossyConversionViaForMember(t *testing.T) {
	mapping := CreateMap[narrowDest, narrowSource]().
		ForMember("Value", Convert(func(s narrowSource) (int8, error) {
			if s.Value > 127 || s.Value < -128 {
				return 0, fmt.Errorf("值 %d 超出 int8 范围", s.Value)
			}

			return int8(s.Value), nil
		}))

	m, err := New(mapping)
	if err != nil {
		t.Fatalf("显式转换的映射配置应初始化成功: %v", err)
	}

	result, err := MapWith[narrowDest](m, narrowSource{Value: 100})
	if err != nil {
		t.Fatalf("映射失败: %v", err)
	}

	if result.Value != 100 {
		t.Fatalf("映射结果错误: %v", result.Value)
	}

	if _, err := MapWith[narrowDest](m, narrowSource{Value: 300}); err == nil {
		t.Fatal("超出范围的值应返回错误")
	}
}
