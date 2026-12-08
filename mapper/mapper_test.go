package mapper_test

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"regexp"
	"testing"

	"github.com/violinness/vforge/mapper"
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

// newTestMapper 给普通用例提供独立的实例。
func newTestMapper(t testing.TB, configs ...mapper.Config) *mapper.Mapper {
	t.Helper()

	m, err := mapper.New(configs...)
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}
	return m
}

// inFreshProcess 让每个修改默认实例的用例在独立进程中运行。
// Initialize 只允许成功一次，进程隔离使这些用例可重复执行。
func inFreshProcess(t *testing.T) bool {
	t.Helper()

	const testEnv = "VFORGE_MAPPER_ISOLATED_TEST"
	if os.Getenv(testEnv) == t.Name() {
		return true
	}

	args := []string{"-test.run=^" + regexp.QuoteMeta(t.Name()) + "$", "-test.v"}
	// 让子进程和父进程将覆盖率数据写到同一个目录。
	if f := flag.Lookup("test.gocoverdir"); f != nil && f.Value.String() != "" {
		args = append(args, "-test.gocoverdir="+f.Value.String())
	}

	cmd := exec.CommandContext(context.Background(), os.Args[0], args...)
	cmd.Env = append(cmd.Environ(), testEnv+"="+t.Name())
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("独立进程中的测试失败: %v\n%s", err, output)
	}
	return false
}

// 独立映射配置
func userMappingConfig() *mapper.Mapping[UserDestination, UserSource] {
	return mapper.CreateMap[UserDestination, UserSource]().
		MapFrom("UserName", "Name").
		MapFrom("Age", "Age")
}

func TestMapper(t *testing.T) {
	if !inFreshProcess(t) {
		return
	}

	// 1. 初始化映射配置
	err := mapper.Initialize(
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
	result, err := mapper.Map[UserDestination](source)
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
	m := newTestMapper(t, userMappingConfig())

	source := &UserSource{Name: "Tom", Age: 25}

	result, err := mapper.MapWith[UserDestination](m, source)
	if err != nil {
		t.Fatalf("指针源映射失败: %v", err)
	}

	if result.UserName != "Tom" || result.Age != 25 {
		t.Fatalf("映射结果错误: %+v", result)
	}
}

func TestMapNilPointerSource(t *testing.T) {
	m := newTestMapper(t, userMappingConfig())

	var source *UserSource

	result, err := mapper.MapWith[UserDestination](m, source)
	if err != nil {
		t.Fatalf("nil 指针源不应报错: %v", err)
	}

	if result != (UserDestination{}) {
		t.Fatalf("nil 指针源应返回零值: %+v", result)
	}
}

func TestMapPointerDestination(t *testing.T) {
	m := newTestMapper(t, userMappingConfig())

	result, err := mapper.MapWith[*UserDestination](m, UserSource{Name: "Tom", Age: 25})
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
	m := newTestMapper(t, userMappingConfig())

	var source *UserSource

	result, err := mapper.MapWith[*UserDestination](m, source)
	if err != nil {
		t.Fatalf("nil 指针源不应报错: %v", err)
	}

	if result != nil {
		t.Fatalf("nil 指针源应返回 nil 目标: %+v", result)
	}
}

func TestMapList(t *testing.T) {
	if !inFreshProcess(t) {
		return
	}

	if err := mapper.Initialize(userMappingConfig()); err != nil {
		t.Fatalf("初始化失败: %v", err)
	}

	sources := []UserSource{
		{Name: "Tom", Age: 25},
		{Name: "Jerry", Age: 30},
	}

	result, err := mapper.MapList[UserDestination](sources)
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
	m := newTestMapper(t, userMappingConfig())

	sources := []*UserSource{
		{Name: "Tom", Age: 25},
		nil,
	}

	result, err := mapper.MapListWith[UserDestination](m, sources)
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
	m := newTestMapper(t, userMappingConfig())

	nilResult, err := mapper.MapListWith[UserDestination](m, []UserSource(nil))
	if err != nil {
		t.Fatalf("nil 切片不应报错: %v", err)
	}

	if nilResult == nil || len(nilResult) != 0 {
		t.Fatalf("nil 切片应返回空切片: %+v", nilResult)
	}

	emptyResult, err := mapper.MapListWith[UserDestination](m, []UserSource{})
	if err != nil {
		t.Fatalf("空切片不应报错: %v", err)
	}

	if emptyResult == nil || len(emptyResult) != 0 {
		t.Fatalf("空切片应返回空切片: %+v", emptyResult)
	}
}

func TestNewInstanceIsolation(t *testing.T) {
	// 不依赖默认实例，两个实例可以持有不同配置。
	first, err := mapper.New(userMappingConfig())
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	second, err := mapper.New(mapper.CreateMap[AccountDestination, AccountSource]().
		MapFrom("UserName", "Name"))
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	// first 只认识 UserSource -> UserDestination。
	if _, err := mapper.MapWith[UserDestination](first, UserSource{Name: "Tom", Age: 25}); err != nil {
		t.Fatalf("first 实例映射失败: %v", err)
	}

	if _, err := mapper.MapWith[AccountDestination](first, AccountSource{Name: "Tom"}); err == nil {
		t.Fatal("first 实例不应认识 AccountSource")
	}

	// second 只认识 AccountSource -> AccountDestination。
	result, err := mapper.MapWith[AccountDestination](second, AccountSource{Name: "Jerry"})
	if err != nil {
		t.Fatalf("second 实例映射失败: %v", err)
	}

	if result.UserName != "Jerry" {
		t.Fatalf("映射结果错误: %+v", result)
	}

	// 默认实例仍未初始化。
	if mapper.Default() != nil {
		t.Fatal("构建实例不应影响默认实例")
	}

	if _, err := mapper.Map[UserDestination](UserSource{Name: "Tom"}); err == nil {
		t.Fatal("默认实例未初始化时应报错")
	}
}

func TestNewReturnsErrorOnInvalidConfig(t *testing.T) {
	// 配置非法时不应产生可用实例。
	m, err := mapper.New(mapper.CreateMap[UserDestination, UserSource]().MapFrom("NotExist", "Name"))
	if err == nil {
		t.Fatal("非法配置应报错")
	}

	if m != nil {
		t.Fatal("失败时不应返回实例")
	}
}

func TestMapTo(t *testing.T) {
	m, err := mapper.New(userMappingConfig())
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
	m, err := mapper.New(userMappingConfig())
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
