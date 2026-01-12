package anno

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type ICRUDRepo[T schema.Tabler] interface {
	GetOneByID(ctx context.Context, id string) (*T, error)
	Insert(ctx context.Context, data T) error
	Update(ctx context.Context, id string, data T) error
	Delete(ctx context.Context, id string) error
}

func NewRepo[T schema.Tabler](db *gorm.DB, redis *redis.Client) *Repo {
	return &Repo{
		DB:    db,
		Redis: redis,
	}
}
func NewCRUDRepo[T schema.Tabler](db *gorm.DB, redis *redis.Client, idField string) *CRUDRepo[T] {
	return &CRUDRepo[T]{
		Repo: Repo{
			DB:    db,
			Redis: redis,
		},
		IDField: idField,
	}
}

type Repo struct {
	DB    *gorm.DB
	Redis *redis.Client
}
type CRUDRepo[T schema.Tabler] struct {
	Component
	Repo
	Anno Anno
	ICRUDRepo[T]
	IDField string
}

func (r *CRUDRepo[T]) GetOneByID(ctx context.Context, id string) (*T, error) {
	var data T
	err := r.DB.Model(new(T)).WithContext(ctx).Where(fmt.Sprintf("%s = ?", r.IDField), id).First(&data).Error
	return &data, err
}
func (r *CRUDRepo[T]) Insert(ctx context.Context, data T) error {
	return r.DB.Model(new(T)).WithContext(ctx).Create(&data).Error
}
func (r *CRUDRepo[T]) Update(ctx context.Context, id string, data T) error {
	return r.DB.Model(new(T)).WithContext(ctx).Where(fmt.Sprintf("%s = ?", r.IDField), id).Updates(&data).Error
}
func (r *CRUDRepo[T]) Delete(ctx context.Context, id string) error {
	return r.DB.Model(new(T)).WithContext(ctx).Delete(fmt.Sprintf("%s = ?", r.IDField), id).Error
}
