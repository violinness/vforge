package core

import "strings"

const (
	// DefaultPage 默认页码
	DefaultPage = 1

	// DefaultPageSize 默认每页条数
	DefaultPageSize = 20

	// MaxPageSize 最大每页条数
	MaxPageSize = 100

	// DefaultSortType 默认排序方向
	DefaultSortType = "desc"
)

// PageRequest 通用分页请求
type PageRequest struct {
	// Page 当前页码
	Page *int `json:"page"`

	// PageSize 每页条数
	PageSize *int `json:"page_size"`

	// SortField 排序字段
	SortField string `json:"sort_field"`

	// SortType 排序方向：asc / desc
	SortType string `json:"sort_type"`

	// PageSkip 分页偏移量，不参与 JSON 序列化
	PageSkip int `json:"-"`

	// PageTake 每页获取条数，不参与 JSON 序列化
	PageTake int `json:"-"`
}

// NewPageRequest 创建默认分页请求
func NewPageRequest() PageRequest {
	request := PageRequest{
		Page:     new(DefaultPage),
		PageSize: new(DefaultPageSize),
		SortType: DefaultSortType,
	}

	request.Normalize()

	return request
}

// Normalize 规范化分页和排序参数
func (p *PageRequest) Normalize() {
	if p.Page == nil || *p.Page < 1 {
		p.Page = new(DefaultPage)
	}

	if p.PageSize == nil || *p.PageSize < 1 {
		p.PageSize = new(DefaultPageSize)
	}

	if *p.PageSize > MaxPageSize {
		p.PageSize = new(MaxPageSize)
	}

	// 计算分页参数
	p.PageTake = *p.PageSize
	p.PageSkip = (*p.Page - 1) * p.PageTake

	// 规范化排序方向
	p.SortType = strings.ToLower(strings.TrimSpace(p.SortType))

	if p.SortType != "asc" && p.SortType != "desc" {
		p.SortType = DefaultSortType
	}
}

// IsAsc 判断是否为升序
func (p *PageRequest) IsAsc() bool {
	return p.SortType == "asc"
}

// IsDesc 判断是否为降序
func (p *PageRequest) IsDesc() bool {
	return p.SortType == "desc"
}
