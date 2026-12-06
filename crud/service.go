package crud

import (
	"context"
	"errors"

	"github.com/violinness/vforge/core"
	"gorm.io/gorm"
)

// CrudService 通用CRUD服务
type CrudService[E any] struct {
	DB          func(ctx context.Context) *gorm.DB // 查询前：按 context 选库/选表
	CurrentUser func(ctx context.Context) (uint, bool)
	BeforeQuery func(*gorm.DB) *gorm.DB // 查询前钩子
	AfterQuery  func([]E) []E           // 查询后钩子
}

// Get 按主键查单条
func (s *CrudService[E]) Get(ctx context.Context, id uint) (*E, error) {
	entity := new(E)
	err := s.DB(ctx).WithContext(ctx).First(entity, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return entity, nil
}

// List 分页查询
func (s *CrudService[E]) List(ctx context.Context, req core.PageRequest, scopes ...Scope) ([]E, int64, error) {
	q := s.DB(ctx).WithContext(ctx).Model(new(E))

	if s.BeforeQuery != nil {
		q = s.BeforeQuery(q)
	}
	for _, scope := range scopes {
		q = scope(q)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var items []E
	if err := q.Offset(req.PageSkip).Limit(req.PageTake).Find(&items).Error; err != nil {
		return nil, 0, err
	}

	if s.AfterQuery != nil {
		items = s.AfterQuery(items)
	}
	return items, total, nil
}
