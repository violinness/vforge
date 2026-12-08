package mapper_test

import (
	"testing"

	"github.com/violinness/vforge/mapper"
)

// BenchSource 基准测试源结构体，20 个字段贴近真实 DTO 规模。
type BenchSource struct {
	F01 string
	F02 int
	F03 int64
	F04 float64
	F05 bool
	F06 string
	F07 int
	F08 int32
	F09 float32
	F10 bool
	F11 string
	F12 int
	F13 int64
	F14 float64
	F15 bool
	F16 string
	F17 int
	F18 int32
	F19 float32
	F20 bool
}

// BenchDestination 基准测试目标结构体。
type BenchDestination struct {
	F01 string
	F02 int
	F03 int64
	F04 float64
	F05 bool
	F06 string
	F07 int
	F08 int32
	F09 float32
	F10 bool
	F11 string
	F12 int
	F13 int64
	F14 float64
	F15 bool
	F16 string
	F17 int
	F18 int32
	F19 float32
	F20 bool
}

func benchSource() BenchSource {
	return BenchSource{
		F01: "a", F02: 2, F03: 3, F04: 4.5, F05: true,
		F06: "f", F07: 7, F08: 8, F09: 9.5, F10: false,
		F11: "k", F12: 12, F13: 13, F14: 14.5, F15: true,
		F16: "p", F17: 17, F18: 18, F19: 19.5, F20: false,
	}
}

func BenchmarkMap(b *testing.B) {
	m := newTestMapper(b, mapper.CreateMap[BenchDestination, BenchSource]())

	source := benchSource()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, err := mapper.MapWith[BenchDestination](m, source); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMapPointer(b *testing.B) {
	m := newTestMapper(b, mapper.CreateMap[BenchDestination, BenchSource]())

	source := benchSource()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, err := mapper.MapWith[*BenchDestination](m, &source); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMapList1000(b *testing.B) {
	m := newTestMapper(b, mapper.CreateMap[BenchDestination, BenchSource]())

	sources := make([]BenchSource, 1000)
	for i := range sources {
		sources[i] = benchSource()
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, err := mapper.MapListWith[BenchDestination](m, sources); err != nil {
			b.Fatal(err)
		}
	}
}
