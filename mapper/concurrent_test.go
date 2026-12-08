package mapper_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/violinness/vforge/mapper"
)

// concDept 并发测试用的嵌套源结构体。
type concDept struct {
	ID   int
	Name string
}

// concDeptDTO 并发测试用的嵌套目标结构体。
type concDeptDTO struct {
	ID       int
	DeptName string
}

// concSource 并发测试用的源结构体。
type concSource struct {
	ID     int
	Name   string
	Status int32
	Dept   concDept
}

// concDestination 并发测试用的目标结构体。
type concDestination struct {
	ID       int
	UserName string
	Status   int64
	Dept     concDeptDTO
}

// newConcMapper 构建并发测试用的映射器实例。
func newConcMapper(t testing.TB) *mapper.Mapper {
	t.Helper()

	m, err := mapper.New(
		mapper.CreateMap[concDeptDTO, concDept]().MapFrom("DeptName", "Name"),
		mapper.CreateMap[concDestination, concSource]().
			MapFrom("UserName", "Name").
			ForMember("Status", mapper.Convert(func(source concSource) (int32, error) {
				return source.Status, nil
			})),
	)
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	return m
}

// concSourceAt 生成可校验的源对象。
func concSourceAt(goroutine int, iteration int) concSource {
	return concSource{
		ID:     goroutine,
		Name:   fmt.Sprintf("u%d-%d", goroutine, iteration),
		Status: int32(iteration),
		Dept:   concDept{ID: iteration, Name: "研发"},
	}
}

// checkConcResult 校验映射结果。
func checkConcResult(dto concDestination, goroutine int, iteration int) error {
	want := concSourceAt(goroutine, iteration)

	if dto.ID != want.ID ||
		dto.UserName != want.Name ||
		dto.Status != int64(want.Status) ||
		dto.Dept.ID != want.Dept.ID ||
		dto.Dept.DeptName != want.Dept.Name {
		return fmt.Errorf("映射结果错误: %+v", dto)
	}

	return nil
}

// TestMapConcurrent 同一个实例在多个 goroutine 之间共享时结果正确。
func TestMapConcurrent(t *testing.T) {
	m := newConcMapper(t)

	const goroutines = 16
	const iterations = 200

	var wg sync.WaitGroup

	errs := make(chan error, goroutines)

	for g := 0; g < goroutines; g++ {
		wg.Add(1)

		go func(g int) {
			defer wg.Done()

			for i := 0; i < iterations; i++ {
				dto, err := mapper.MapWith[concDestination](m, concSourceAt(g, i))
				if err != nil {
					errs <- err
					return
				}

				if err := checkConcResult(dto, g, i); err != nil {
					errs <- err
					return
				}
			}
		}(g)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Fatal(err)
	}
}

// TestMapListAndMapToConcurrent 批量转换与 MapTo 并发调用安全。
func TestMapListAndMapToConcurrent(t *testing.T) {
	m := newConcMapper(t)

	const goroutines = 8
	const iterations = 100

	var wg sync.WaitGroup

	errs := make(chan error, goroutines*2)

	for g := 0; g < goroutines; g++ {
		wg.Add(1)

		go func(g int) {
			defer wg.Done()

			for i := 0; i < iterations; i++ {
				sources := []concSource{
					concSourceAt(g, i),
					concSourceAt(g, i+1),
				}

				dtos, err := mapper.MapListWith[concDestination](m, sources)
				if err != nil {
					errs <- err
					return
				}

				if len(dtos) != 2 {
					errs <- fmt.Errorf("批量映射长度错误: %d", len(dtos))
					return
				}

				if err := checkConcResult(dtos[0], g, i); err != nil {
					errs <- err
					return
				}

				var dto concDestination
				if err := m.MapTo(&dto, sources[1]); err != nil {
					errs <- err
					return
				}

				if err := checkConcResult(dto, g, i+1); err != nil {
					errs <- err
					return
				}
			}
		}(g)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Fatal(err)
	}
}

// TestNewConcurrent 并发构建实例互不干扰。
func TestNewConcurrent(t *testing.T) {
	const count = 16

	var wg sync.WaitGroup

	instances := make([]*mapper.Mapper, count)
	errs := make([]error, count)

	for i := 0; i < count; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			instances[i], errs[i] = mapper.New(
				mapper.CreateMap[concDeptDTO, concDept]().MapFrom("DeptName", "Name"),
				mapper.CreateMap[concDestination, concSource]().MapFrom("UserName", "Name"),
			)
		}(i)
	}

	wg.Wait()

	for i := range errs {
		if errs[i] != nil {
			t.Fatalf("第 %d 个实例构建失败: %v", i, errs[i])
		}
	}

	for i, m := range instances {
		dto, err := mapper.MapWith[concDestination](m, concSource{ID: i, Name: "Tom"})
		if err != nil {
			t.Fatalf("第 %d 个实例映射失败: %v", i, err)
		}

		if dto.UserName != "Tom" {
			t.Fatalf("第 %d 个实例映射结果错误: %+v", i, dto)
		}
	}
}

func TestNewConcurrentWithSharedConfig(t *testing.T) {
	config := mapper.CreateMap[concDeptDTO, concDept]().MapFrom("DeptName", "Name")
	start := make(chan struct{})
	var wg sync.WaitGroup

	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			m, err := mapper.New(config)
			if err != nil {
				t.Error(err)
				return
			}
			got, err := mapper.MapWith[concDeptDTO](m, concDept{Name: "Engineering"})
			if err != nil || got.DeptName != "Engineering" {
				t.Errorf("MapWith() = %+v, %v", got, err)
			}
		}()
	}
	close(start)
	wg.Wait()
}

// TestInitializeConcurrent 并发初始化时只有一个 goroutine 成功。
func TestInitializeConcurrent(t *testing.T) {
	if !inFreshProcess(t) {
		return
	}

	const count = 32

	var wg sync.WaitGroup

	errs := make([]error, count)

	for i := 0; i < count; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			errs[i] = mapper.Initialize(
				mapper.CreateMap[concDeptDTO, concDept]().MapFrom("DeptName", "Name"),
				mapper.CreateMap[concDestination, concSource]().MapFrom("UserName", "Name"),
			)
		}(i)
	}

	wg.Wait()

	succeeded := 0

	for i, err := range errs {
		if err == nil {
			succeeded++
			continue
		}

		if !errors.Is(err, mapper.ErrAlreadyInitialized) {
			t.Fatalf("第 %d 次初始化应返回 ErrAlreadyInitialized，实际: %v", i, err)
		}
	}

	if succeeded != 1 {
		t.Fatalf("应当恰好成功一次，实际成功 %d 次", succeeded)
	}

	dto, err := mapper.Map[concDestination](concSource{ID: 1, Name: "Tom"})
	if err != nil {
		t.Fatalf("默认实例映射失败: %v", err)
	}

	if dto.UserName != "Tom" {
		t.Fatalf("默认实例映射结果错误: %+v", dto)
	}
}
