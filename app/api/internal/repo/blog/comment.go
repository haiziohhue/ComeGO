//go:generate mockgen -source=comment.go -destination=./mocks/comment_mock.go -package=mocks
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
	CommentRepo interface {
		anno.ICRUDRepo[*model.Comment]
		anno.Component
		List(ctx context.Context, search dto.QueryCommentCond) ([]*model.Comment, int64, error)
	}
	customComment struct {
		anno.CRUDRepo[*model.Comment]
		q *gen.Query
	}
)

func (d *customComment) Provider() wire.ProviderSet {
	return wire.NewSet(NewComment)
}
func NewComment(query *gen.Query, db *gorm.DB, client *redis.Client) CommentRepo {
	return &customComment{
		CRUDRepo: anno.CRUDRepo[*model.Comment]{
			Repo: anno.Repo{
				DB:    db,
				Redis: client,
			},
			IDField: "id",
		},
		q: query,
	}
}
func (d *customComment) List(ctx context.Context, search dto.QueryCommentCond) ([]*model.Comment, int64, error) {
	return d.q.Comment.WithContext(ctx).FindByPage((search.Page-1)*search.Size, search.Size)
}
