package mapper_test

import (
	"testing"

	"github.com/violinness/vforge/mapper"
)

// fuzzDept 模糊测试用的嵌套源结构体。
type fuzzDept struct {
	ID   int64
	Name string
}

// fuzzDeptDTO 模糊测试用的嵌套目标结构体。
type fuzzDeptDTO struct {
	ID       int64
	DeptName string
}

// fuzzSource 模糊测试用的源结构体。
type fuzzSource struct {
	Name    string
	Age     int64
	Enabled bool
	Tags    []byte
	Dept    *fuzzDept
}

// fuzzDestination 模糊测试用的目标结构体。
type fuzzDestination struct {
	Name    string
	Age     int64
	Enabled bool
	Tags    []byte
	Dept    *fuzzDeptDTO
}

// newFuzzMapper 构建模糊测试用的映射器实例。
func newFuzzMapper(t testing.TB) *mapper.Mapper {
	t.Helper()

	m, err := mapper.New(
		mapper.CreateMap[fuzzDeptDTO, fuzzDept]().MapFrom("DeptName", "Name"),
		mapper.CreateMap[fuzzDestination, fuzzSource](),
	)
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	return m
}

// FuzzMap 任意字段取值都不应 panic，且映射结果与源一致。
func FuzzMap(f *testing.F) {
	m := newFuzzMapper(f)

	f.Add("Tom", int64(25), true, []byte("tag"), int64(1), "研发")
	f.Add("", int64(0), false, []byte(nil), int64(0), "")

	f.Fuzz(func(
		t *testing.T,
		name string,
		age int64,
		enabled bool,
		tags []byte,
		deptID int64,
		deptName string,
	) {
		source := fuzzSource{
			Name:    name,
			Age:     age,
			Enabled: enabled,
			Tags:    tags,
			Dept:    &fuzzDept{ID: deptID, Name: deptName},
		}

		dto, err := mapper.MapWith[fuzzDestination](m, source)
		if err != nil {
			t.Fatalf("映射失败: %v", err)
		}

		if dto.Name != name {
			t.Fatalf("Name 不一致: %q != %q", dto.Name, name)
		}

		if dto.Age != age {
			t.Fatalf("Age 不一致: %d != %d", dto.Age, age)
		}

		if dto.Enabled != enabled {
			t.Fatalf("Enabled 不一致: %v != %v", dto.Enabled, enabled)
		}

		if len(dto.Tags) != len(tags) {
			t.Fatalf("Tags 长度不一致: %d != %d", len(dto.Tags), len(tags))
		}

		if dto.Dept == nil {
			t.Fatal("Dept 不应为 nil")
		}

		if dto.Dept.ID != deptID || dto.Dept.DeptName != deptName {
			t.Fatalf("Dept 不一致: %+v", dto.Dept)
		}
	})
}

// FuzzMapTo 复用目标对象时任意取值都不应 panic。
func FuzzMapTo(f *testing.F) {
	m := newFuzzMapper(f)

	f.Add("Tom", int64(25), true)
	f.Add("", int64(0), false)

	f.Fuzz(func(t *testing.T, name string, age int64, enabled bool) {
		var dto fuzzDestination

		if err := m.MapTo(&dto, fuzzSource{
			Name:    name,
			Age:     age,
			Enabled: enabled,
		}); err != nil {
			t.Fatalf("MapTo 失败: %v", err)
		}

		if dto.Name != name || dto.Age != age || dto.Enabled != enabled {
			t.Fatalf("映射结果错误: %+v", dto)
		}

		// 源没有 Dept 时目标应保持零值。
		if dto.Dept != nil {
			t.Fatalf("nil 嵌套指针应保持 nil: %+v", dto.Dept)
		}
	})
}

// FuzzMapNilSource 源为 nil 指针时始终返回零值目标且不报错。
func FuzzMapNilSource(f *testing.F) {
	m := newFuzzMapper(f)

	f.Add("Tom")

	f.Fuzz(func(t *testing.T, _ string) {
		var source *fuzzSource

		dto, err := mapper.MapWith[fuzzDestination](m, source)
		if err != nil {
			t.Fatalf("nil 源不应报错: %v", err)
		}

		if dto.Name != "" || dto.Age != 0 || dto.Enabled || dto.Tags != nil || dto.Dept != nil {
			t.Fatalf("nil 源应返回零值目标: %+v", dto)
		}
	})
}
