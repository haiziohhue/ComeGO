//go:generate mockgen -source=setting.go -destination=./mocks/setting_mock.go -package=mocks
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
	SettingRepo interface {
		anno.ICRUDRepo[*model.Setting]
		anno.Component
		List(ctx context.Context, search dto.QuerySettingCond) ([]*model.Setting, int64, error)
	}
	customSetting struct {
		anno.CRUDRepo[*model.Setting]
		q *gen.Query
	}
)

func (d *customSetting) Provider() wire.ProviderSet {
	return wire.NewSet(NewSetting)
}
func NewSetting(query *gen.Query, db *gorm.DB, client *redis.Client) SettingRepo {
	return &customSetting{
		CRUDRepo: anno.CRUDRepo[*model.Setting]{
			Repo: anno.Repo{
				DB:    db,
				Redis: client,
			},
			IDField: "id",
		},
		q: query,
	}
}
func (d *customSetting) List(ctx context.Context, search dto.QuerySettingCond) ([]*model.Setting, int64, error) {
	return d.q.Setting.WithContext(ctx).FindByPage((search.Page-1)*search.Size, search.Size)
}
