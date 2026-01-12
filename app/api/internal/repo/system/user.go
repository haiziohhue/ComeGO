//go:generate mockgen -source=user.go -destination=./mocks/user_mock.go -package=mocks
package system

import (
	"ComeGO/app/api/internal/entity/dto"
	"ComeGO/app/api/internal/entity/gen"
	"ComeGO/app/api/internal/entity/model"
	"ComeGO/pkg/anno"
	"context"

	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type (
	UserRepo interface {
		anno.ICRUDRepo[*model.User]
		anno.Component
		List(ctx context.Context, search dto.QueryUserCond) ([]*model.User, int64, error)
	}
	customUser struct {
		anno.CRUDRepo[*model.User]
		q *gen.Query
	}
)

func (d *customUser) Provider() wire.ProviderSet {
	return wire.NewSet(NewUser)
}
func NewUser(query *gen.Query, db *gorm.DB, client *redis.Client) UserRepo {
	return &customUser{
		CRUDRepo: anno.CRUDRepo[*model.User]{
			Repo: anno.Repo{
				DB:    db,
				Redis: client,
			},
			IDField: "id",
		},
		q: query,
	}
}
func (d *customUser) List(ctx context.Context, search dto.QueryUserCond) ([]*model.User, int64, error) {
	return d.q.User.WithContext(ctx).FindByPage((search.Page-1)*search.Size, search.Size)
}
