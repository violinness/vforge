package crud

import (
	"time"

	"gorm.io/gorm"
)

// BaseEntity 实体基类，嵌入后获得主键、审计、软删除能力
type BaseEntity struct {
	ID        uint           `Gorm:"primaryKey;autoIncrement" json:"-"`
	CreatedAt time.Time      `json:"-"`
	UpdatedAt time.Time      `json:"-"`
	CreatedBy uint           `json:"-"`
	UpdatedBy uint           `json:"-"`
	DeletedAt gorm.DeletedAt `Gorm:"index" json:"-"`
}

// SetID 设置主键，供服务层清零使用
func (b *BaseEntity) SetID(id uint) { b.ID = id }

// SetCreatedBy 设置创建人，供服务层注入
func (b *BaseEntity) SetCreatedBy(id uint) { b.CreatedBy = id }

// SetUpdatedBy 设置更新人，供服务层注入
func (b *BaseEntity) SetUpdatedBy(id uint) { b.UpdatedBy = id }
