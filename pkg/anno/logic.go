package anno

import (
	"context"

	"gorm.io/gorm/schema"
)

type ICRUDLogic[T schema.Tabler] interface {
	GetOne(ctx context.Context, id string) (*T, error)
	Insert(ctx context.Context, data T) error
	Update(ctx context.Context, id string, data T) error
	Delete(ctx context.Context, id string) error
}
type CRUDLogic[T schema.Tabler] struct {
	Component
	Anno Anno
	ICRUDLogic[T]
	Repo ICRUDRepo[T]
}

func NewCRUDLogic[T schema.Tabler](repo ICRUDRepo[T]) *CRUDLogic[T] {
	return &CRUDLogic[T]{
		Repo: repo,
	}
}
func (logic *CRUDLogic[T]) GetOne(ctx context.Context, id string) (*T, error) {
	return logic.Repo.GetOneByID(ctx, id)
}
func (logic *CRUDLogic[T]) Insert(ctx context.Context, data T) error {
	return logic.Repo.Insert(ctx, data)
}
func (logic *CRUDLogic[T]) Update(ctx context.Context, id string, data T) error {
	return logic.Repo.Update(ctx, id, data)
}
func (logic *CRUDLogic[T]) Delete(ctx context.Context, id string) error {
	return logic.Repo.Delete(ctx, id)
}
