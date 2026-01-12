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

func NewRoleLogic(repo system.RoleRepo) RoleLogic {
	logic := &customRole{
		CRUDLogic: anno.CRUDLogic[*model.Role]{
			Repo: repo,
		},
		repo: repo,
	}
	return logic
}

type (
	RoleLogic interface {
		anno.ICRUDLogic[*model.Role]
		GetList(ctx context.Context, req dto.QueryRoleCond) (*def.ListData[model.Role], error)
	}
	customRole struct {
		anno.CRUDLogic[*model.Role]
		repo system.RoleRepo
	}
)

func (srv *customRole) Provider() wire.ProviderSet {
	return wire.NewSet(NewRoleLogic)
}
func (srv *customRole) GetList(ctx context.Context, req dto.QueryRoleCond) (*def.ListData[model.Role], error) {
	list, i, err := srv.repo.List(ctx, req)
	if err != nil {
		return nil, err
	}
	// 将指针切片转换为值切片
	rows := make([]model.Role, len(list))
	for i, item := range list {
		rows[i] = *item
	}
	return &def.ListData[model.Role]{
		Total: i,
		Row:   rows,
	}, nil
}
