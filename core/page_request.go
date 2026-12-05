package core

// PageRequest 通用分页请求
type PageRequest struct {
	Page     *int    `json:"page" default:"1"`
	PageSize *int    `json:"page_size" default:"20"`
	SortType *string `json:"sort_type" default:"desc"`
}
