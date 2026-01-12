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

func NewUserLogic(repo system.UserRepo) UserLogic {
	logic := &customUser{
		CRUDLogic: anno.CRUDLogic[*model.User]{
			Repo: repo,
		},
		repo: repo,
	}
	return logic
}

type (
	UserLogic interface {
		anno.ICRUDLogic[*model.User]
		GetList(ctx context.Context, req dto.QueryUserCond) (*def.ListData[model.User], error)
	}
	customUser struct {
		anno.CRUDLogic[*model.User]
		repo system.UserRepo
	}
)

func (srv *customUser) Provider() wire.ProviderSet {
	return wire.NewSet(NewUserLogic)
}
func (srv *customUser) GetList(ctx context.Context, req dto.QueryUserCond) (*def.ListData[model.User], error) {
	list, i, err := srv.repo.List(ctx, req)
	if err != nil {
		return nil, err
	}
	// 将指针切片转换为值切片
	rows := make([]model.User, len(list))
	for i, item := range list {
		rows[i] = *item
	}
	return &def.ListData[model.User]{
		Total: i,
		Row:   rows,
	}, nil
}
