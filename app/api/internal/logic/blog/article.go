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

func NewArticleLogic(repo blog.ArticleRepo) ArticleLogic {
	logic := &customArticle{
		CRUDLogic: anno.CRUDLogic[*model.Article]{
			Repo: repo,
		},
		repo: repo,
	}
	return logic
}

type (
	ArticleLogic interface {
		anno.ICRUDLogic[*model.Article]
		GetList(ctx context.Context, req dto.QueryArticleCond) (*def.ListData[model.Article], error)
	}
	customArticle struct {
		anno.CRUDLogic[*model.Article]
		repo blog.ArticleRepo
	}
)

func (srv *customArticle) Provider() wire.ProviderSet {
	return wire.NewSet(NewArticleLogic)
}
func (srv *customArticle) GetList(ctx context.Context, req dto.QueryArticleCond) (*def.ListData[model.Article], error) {
	list, i, err := srv.repo.List(ctx, req)
	if err != nil {
		return nil, err
	}
	// 将指针切片转换为值切片
	rows := make([]model.Article, len(list))
	for i, item := range list {
		rows[i] = *item
	}
	return &def.ListData[model.Article]{
		Total: i,
		Row:   rows,
	}, nil
}
