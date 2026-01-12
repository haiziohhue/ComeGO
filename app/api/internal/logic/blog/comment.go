package blog

import (
	"ComeGO/app/api/internal/entity/dto"
	"ComeGO/app/api/internal/entity/model"
	"ComeGO/app/api/internal/repo/blog"
	"ComeGO/pkg/anno"
	"ComeGO/pkg/def"
	"context"

	"github.com/google/wire"
)

func NewCommentLogic(repo blog.CommentRepo) CommentLogic {
	logic := &customComment{
		CRUDLogic: anno.CRUDLogic[*model.Comment]{
			Repo: repo,
		},
		repo: repo,
	}
	return logic
}

type (
	CommentLogic interface {
		anno.ICRUDLogic[*model.Comment]
		GetList(ctx context.Context, req dto.QueryCommentCond) (*def.ListData[model.Comment], error)
	}
	customComment struct {
		anno.CRUDLogic[*model.Comment]
		repo blog.CommentRepo
	}
)

func (srv *customComment) Provider() wire.ProviderSet {
	return wire.NewSet(NewCommentLogic)
}
func (srv *customComment) GetList(ctx context.Context, req dto.QueryCommentCond) (*def.ListData[model.Comment], error) {
	list, i, err := srv.repo.List(ctx, req)
	if err != nil {
		return nil, err
	}
	// 将指针切片转换为值切片
	rows := make([]model.Comment, len(list))
	for i, item := range list {
		rows[i] = *item
	}
	return &def.ListData[model.Comment]{
		Total: i,
		Row:   rows,
	}, nil
}
