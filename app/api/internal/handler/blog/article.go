package blog

import (
	"ComeGO/app/api/internal/entity/dto"
	"ComeGO/app/api/internal/entity/model"
	"ComeGO/app/api/internal/logic/blog"
	"ComeGO/pkg/anno"
	"ComeGO/pkg/def"
	"ComeGO/pkg/errs"
	"ComeGO/pkg/warp"
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"
)

type ArticleCtrl struct {
	anno.Handler
	anno.DefaultCRUD[*model.Article]
	Logic blog.ArticleLogic
}

func (ctrl *ArticleCtrl) Provider() wire.ProviderSet {
	return wire.NewSet(NewArticle)
}

func NewArticle(engine *gin.Engine, logic blog.ArticleLogic) ArticleCtrl {
	Handler := anno.Handler{
		Prefix:     "/blog/Article",
		Permission: def.PlatformAdmin,
		Engine:     engine,
	}
	CRUD := anno.DefaultCRUD[*model.Article]{
		Logic: logic,
	}
	ctrl := ArticleCtrl{
		DefaultCRUD: CRUD,
		Handler:     Handler,
		Logic:       logic,
	}
	ctrl.GET("/", ctrl.List)
	ctrl.GET("/:id", ctrl.GetOne)
	ctrl.POST("/", ctrl.Create)
	ctrl.PUT("/:id", ctrl.Update)
	ctrl.DELETE("/:id", ctrl.Remove)
	ctrl.Register()
	return ctrl
}

// List 列表
//
//	@Summary		获取列表
//	@Description	获取列表
//	@Tags			Article
//	@Param			params	query		dto.QueryArticleCond	true	"查询参数"
//	@Success		200		{object}	def.ListResp[model.Article]
//	@Router			/blog/Article [get]
func (ctrl *ArticleCtrl) List(c *gin.Context) {
	var req dto.QueryArticleCond
	err := c.ShouldBind(&req)
	if err != nil {
		warp.Error(c, errs.New(errs.IllegalParam))
		return
	}
	list, err := ctrl.Logic.GetList(context.Background(), req)
	if err != nil {
		warp.ErrorWithCode(c, errs.NotFoundData)
		return
	}
	warp.Resp(c, list)
}

// GetOne 详情
//
//	@Summary		获取详情
//	@Description	获取详情
//	@Tags			Article
//	@Param			id		path		string	true	"Article ID"
//	@Success		200		{object}	def.Response[model.Article]
//	@Router			/blog/Article/:id [get]
func (ctrl *ArticleCtrl) GetOne(c *gin.Context) {
	ctrl.DefaultCRUD.GetOne(c)
}

// Create 创建
//
//	@Summary		创建
//	@Description	创建
//	@Tags			Article
//	@Param			article	body		model.Article	true	"model.Article"
//	@Success		200		{object}	def.Response[int32]
//	@Router			/blog/Article [post]
func (ctrl *ArticleCtrl) Create(c *gin.Context) {
	ctrl.DefaultCRUD.Create(c)
}

// Update 更新
//
//	@Summary		更新数据
//	@Description	更新数据
//	@Tags			Article
//	@Param			id		path		string			true	"Article ID"
//	@Param			article	body		model.Article	true	"model.Article"
//	@Success		200		{object}	def.Response[any]
//	@Router			/blog/Article/:id [put]
func (ctrl *ArticleCtrl) Update(c *gin.Context) {
	ctrl.DefaultCRUD.Update(c)
}

// Remove 删除
//
//	@Summary		删除
//	@Description	删除
//	@Tags			Article
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			id	path		string	true	"Article ID"
//	@Success		200	{object}	def.Response[any]
//	@Router			/blog/Article/:id [delete]
func (ctrl *ArticleCtrl) Remove(c *gin.Context) {
	ctrl.DefaultCRUD.Delete(c)
}
