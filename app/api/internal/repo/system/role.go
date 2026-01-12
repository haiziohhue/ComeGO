//go:generate mockgen -source=role.go -destination=./mocks/role_mock.go -package=mocks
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
	RoleRepo interface {
		anno.ICRUDRepo[*model.Role]
		anno.Component
		List(ctx context.Context, search dto.QueryRoleCond) ([]*model.Role, int64, error)
	}
	customRole struct {
		anno.CRUDRepo[*model.Role]
		q *gen.Query
	}
)

func (d *customRole) Provider() wire.ProviderSet {
	return wire.NewSet(NewRole)
}
func NewRole(query *gen.Query, db *gorm.DB, client *redis.Client) RoleRepo {
	return &customRole{
		CRUDRepo: anno.CRUDRepo[*model.Role]{
			Repo: anno.Repo{
				DB:    db,
				Redis: client,
			},
			IDField: "id",
		},
		q: query,
	}
}
func (d *customRole) List(ctx context.Context, search dto.QueryRoleCond) ([]*model.Role, int64, error) {
	return d.q.Role.WithContext(ctx).FindByPage((search.Page-1)*search.Size, search.Size)
}
