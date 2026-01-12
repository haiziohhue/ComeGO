//go:generate mockgen -source=article.go -destination=./mocks/article_mock.go -package=mocks
package blog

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
	ArticleRepo interface {
		anno.ICRUDRepo[*model.Article]
		anno.Component
		List(ctx context.Context, search dto.QueryArticleCond) ([]*model.Article, int64, error)
	}
	customArticle struct {
		anno.CRUDRepo[*model.Article]
		q *gen.Query
	}
)

func (d *customArticle) Provider() wire.ProviderSet {
	return wire.NewSet(NewArticle)
}
func NewArticle(query *gen.Query, db *gorm.DB, client *redis.Client) ArticleRepo {
	return &customArticle{
		CRUDRepo: anno.CRUDRepo[*model.Article]{
			Repo: anno.Repo{
				DB:    db,
				Redis: client,
			},
			IDField: "id",
		},
		q: query,
	}
}
func (d *customArticle) List(ctx context.Context, search dto.QueryArticleCond) ([]*model.Article, int64, error) {
	return d.q.Article.WithContext(ctx).FindByPage((search.Page-1)*search.Size, search.Size)
}
