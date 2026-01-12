package system

import (
	"ComeGO/app/api/internal/entity/dto"
	"ComeGO/app/api/internal/entity/model"
	"ComeGO/app/api/internal/logic/system"
	"ComeGO/pkg/anno"
	"ComeGO/pkg/def"
	"ComeGO/pkg/errs"
	"ComeGO/pkg/warp"
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"
)

type UserCtrl struct {
	anno.Handler
	anno.DefaultCRUD[*model.User]
	Logic system.UserLogic
}

func (ctrl *UserCtrl) Provider() wire.ProviderSet {
	return wire.NewSet(NewUser)
}

func NewUser(engine *gin.Engine, logic system.UserLogic) UserCtrl {
	Handler := anno.Handler{
		Prefix:     "/sys/User",
		Permission: def.PlatformAdmin,
		Engine:     engine,
	}
	CRUD := anno.DefaultCRUD[*model.User]{
		Logic: logic,
	}
	ctrl := UserCtrl{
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
//	@Tags			User
//	@Param			params	query		dto.QueryUserCond	true	"查询参数"
//	@Success		200		{object}	def.ListResp[model.User]
//	@Router			/sys/User [get]
func (ctrl *UserCtrl) List(c *gin.Context) {
	var req dto.QueryUserCond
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
//	@Tags			User
//	@Param			id		path		string	true	"User ID"
//	@Success		200		{object}	def.Response[model.User]
//	@Router			/sys/User/:id [get]
func (ctrl *UserCtrl) GetOne(c *gin.Context) {
	ctrl.DefaultCRUD.GetOne(c)
}

// Create 创建
//
//	@Summary		创建
//	@Description	创建
//	@Tags			User
//	@Param			user	body		model.User	true	"model.User"
//	@Success		200		{object}	def.Response[int32]
//	@Router			/sys/User [post]
func (ctrl *UserCtrl) Create(c *gin.Context) {
	ctrl.DefaultCRUD.Create(c)
}

// Update 更新
//
//	@Summary		更新数据
//	@Description	更新数据
//	@Tags			User
//	@Param			id		path		string		true	"User ID"
//	@Param			user	body		model.User	true	"model.User"
//	@Success		200		{object}	def.Response[any]
//	@Router			/sys/User/:id [put]
func (ctrl *UserCtrl) Update(c *gin.Context) {
	ctrl.DefaultCRUD.Update(c)
}

// Remove 删除
//
//	@Summary		删除
//	@Description	删除
//	@Tags			User
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			id	path		string	true	"User ID"
//	@Success		200	{object}	def.Response[any]
//	@Router			/sys/User/:id [delete]
func (ctrl *UserCtrl) Remove(c *gin.Context) {
	ctrl.DefaultCRUD.Delete(c)
}
