package mapper_test

import (
	"strings"
	"testing"

	"github.com/violinness/vforge/mapper"
)

// ReportSource 诊断报告测试源结构体。
type ReportSource struct {
	ID     int
	Name   string
	Status int32
	Dept   Dept
	Extra  string
}

// ReportDestination 诊断报告测试目标结构体。
type ReportDestination struct {
	ID        int
	UserName  string
	Status    int64
	Dept      DeptDTO
	Secret    string
	CreatedAt string
	hidden    string
}

func TestMappingsInfo(t *testing.T) {
	m, err := mapper.New(
		deptMappingConfig(),
		mapper.CreateMap[ReportDestination, ReportSource]().
			MapFrom("UserName", "Name").
			ForMember("Status", mapper.Convert(func(source ReportSource) (int32, error) {
				return source.Status, nil
			})).
			Ignore("Secret"),
	)
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	infos := m.Mappings()
	if len(infos) != 2 {
		t.Fatalf("应有 2 条映射配置: %d", len(infos))
	}

	var target *mapper.MappingInfo

	for i := range infos {
		if infos[i].Destination == "mapper_test.ReportDestination" {
			target = &infos[i]
		}
	}

	if target == nil {
		t.Fatal("未找到 ReportDestination 的映射信息")
	}

	kinds := make(map[string]mapper.FieldKind, len(target.Fields))
	for _, field := range target.Fields {
		kinds[field.Destination] = field.Kind
	}

	expect := map[string]mapper.FieldKind{
		"ID":        mapper.FieldMapped,
		"UserName":  mapper.FieldMapped,
		"Status":    mapper.FieldCustom,
		"Dept":      mapper.FieldNested,
		"Secret":    mapper.FieldIgnored,
		"CreatedAt": mapper.FieldUnmapped,
		"hidden":    mapper.FieldUnexported,
	}

	for name, want := range expect {
		if kinds[name] != want {
			t.Fatalf("字段 %s 应为 %s，实际 %s", name, want, kinds[name])
		}
	}

	// MapFrom 记录的源字段名。
	for _, field := range target.Fields {
		if field.Destination == "UserName" && field.Source != "Name" {
			t.Fatalf("UserName 应来自 Name，实际 %s", field.Source)
		}
	}
}

func TestReportText(t *testing.T) {
	m, err := mapper.New(
		deptMappingConfig(),
		mapper.CreateMap[ReportDestination, ReportSource]().MapFrom("UserName", "Name"),
	)
	if err != nil {
		t.Fatalf("构建实例失败: %v", err)
	}

	report := m.Report()

	for _, want := range []string{
		"mapper report: 2 mapping(s)",
		"mapper_test.ReportSource -> mapper_test.ReportDestination",
		"mapped",
		"unmapped",
		"unexported",
		"nested",
		"<- Name",
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("报告应包含 %q:\n%s", want, report)
		}
	}

	t.Logf("\n%s", report)
}

func TestReportNotInitialized(t *testing.T) {
	if report := mapper.Report(); report != "mapper: not initialized" {
		t.Fatalf("未初始化时应返回提示: %s", report)
	}

	if infos := mapper.Mappings(); infos != nil {
		t.Fatalf("未初始化时应返回 nil: %+v", infos)
	}
}
