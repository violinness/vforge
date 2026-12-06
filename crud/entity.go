package crud

// Entity 实体接口
type Entity interface {
	SetID(uint)
	SetCreatedBy(uint)
	SetUpdatedBy(uint)
}
