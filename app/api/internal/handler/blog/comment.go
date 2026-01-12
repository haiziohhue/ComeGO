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

type CommentCtrl struct {
	anno.Handler
	anno.DefaultCRUD[*model.Comment]
	Logic blog.CommentLogic
}

func (ctrl *CommentCtrl) Provider() wire.ProviderSet {
	return wire.NewSet(NewComment)
}

func NewComment(engine *gin.Engine, logic blog.CommentLogic) CommentCtrl {
	Handler := anno.Handler{
		Prefix:     "/blog/Comment",
		Permission: def.PlatformAdmin,
		Engine:     engine,
	}
	CRUD := anno.DefaultCRUD[*model.Comment]{
		Logic: logic,
	}
	ctrl := CommentCtrl{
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
//	@Tags			Comment
//	@Param			params	query		dto.QueryCommentCond	true	"查询参数"
//	@Success		200		{object}	def.ListResp[model.Comment]
//	@Router			/blog/Comment [get]
func (ctrl *CommentCtrl) List(c *gin.Context) {
	var req dto.QueryCommentCond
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
//	@Tags			Comment
//	@Param			id		path		string	true	"Comment ID"
//	@Success		200		{object}	def.Response[model.Comment]
//	@Router			/blog/Comment/:id [get]
func (ctrl *CommentCtrl) GetOne(c *gin.Context) {
	ctrl.DefaultCRUD.GetOne(c)
}

// Create 创建
//
//	@Summary		创建
//	@Description	创建
//	@Tags			Comment
//	@Param			comment	body		model.Comment	true	"model.Comment"
//	@Success		200		{object}	def.Response[int32]
//	@Router			/blog/Comment [post]
func (ctrl *CommentCtrl) Create(c *gin.Context) {
	ctrl.DefaultCRUD.Create(c)
}

// Update 更新
//
//	@Summary		更新数据
//	@Description	更新数据
//	@Tags			Comment
//	@Param			id		path		string			true	"Comment ID"
//	@Param			comment	body		model.Comment	true	"model.Comment"
//	@Success		200		{object}	def.Response[any]
//	@Router			/blog/Comment/:id [put]
func (ctrl *CommentCtrl) Update(c *gin.Context) {
	ctrl.DefaultCRUD.Update(c)
}

// Remove 删除
//
//	@Summary		删除
//	@Description	删除
//	@Tags			Comment
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			id	path		string	true	"Comment ID"
//	@Success		200	{object}	def.Response[any]
//	@Router			/blog/Comment/:id [delete]
func (ctrl *CommentCtrl) Remove(c *gin.Context) {
	ctrl.DefaultCRUD.Delete(c)
}
