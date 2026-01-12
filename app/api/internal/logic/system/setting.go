package system

import (
	"ComeGO/app/api/internal/entity/dto"
	"ComeGO/app/api/internal/entity/model"
	"ComeGO/app/api/internal/repo/system"
	"ComeGO/pkg/anno"
	"ComeGO/pkg/def"
	"context"

	"github.com/google/wire"
)

func NewSettingLogic(repo system.SettingRepo) SettingLogic {
	logic := &customSetting{
		CRUDLogic: anno.CRUDLogic[*model.Setting]{
			Repo: repo,
		},
		repo: repo,
	}
	return logic
}

type (
	SettingLogic interface {
		anno.ICRUDLogic[*model.Setting]
		GetList(ctx context.Context, req dto.QuerySettingCond) (*def.ListData[model.Setting], error)
	}
	customSetting struct {
		anno.CRUDLogic[*model.Setting]
		repo system.SettingRepo
	}
)

func (srv *customSetting) Provider() wire.ProviderSet {
	return wire.NewSet(NewSettingLogic)
}
func (srv *customSetting) GetList(ctx context.Context, req dto.QuerySettingCond) (*def.ListData[model.Setting], error) {
	list, i, err := srv.repo.List(ctx, req)
	if err != nil {
		return nil, err
	}
	// 将指针切片转换为值切片
	rows := make([]model.Setting, len(list))
	for i, item := range list {
		rows[i] = *item
	}
	return &def.ListData[model.Setting]{
		Total: i,
		Row:   rows,
	}, nil
}
