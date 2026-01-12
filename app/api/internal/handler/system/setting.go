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

type SettingCtrl struct {
	anno.Handler
	anno.DefaultCRUD[*model.Setting]
	Logic system.SettingLogic
}

func (ctrl *SettingCtrl) Provider() wire.ProviderSet {
	return wire.NewSet(NewSetting)
}

func NewSetting(engine *gin.Engine, logic system.SettingLogic) SettingCtrl {
	Handler := anno.Handler{
		Prefix:     "/sys/Setting",
		Permission: def.PlatformAdmin,
		Engine:     engine,
	}
	CRUD := anno.DefaultCRUD[*model.Setting]{
		Logic: logic,
	}
	ctrl := SettingCtrl{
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
//	@Tags			Setting
//	@Param			params	query		dto.QuerySettingCond	true	"查询参数"
//	@Success		200		{object}	def.ListResp[model.Setting]
//	@Router			/sys/Setting [get]
func (ctrl *SettingCtrl) List(c *gin.Context) {
	var req dto.QuerySettingCond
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
//	@Tags			Setting
//	@Param			id		path		string	true	"Setting ID"
//	@Success		200		{object}	def.Response[model.Setting]
//	@Router			/sys/Setting/:id [get]
func (ctrl *SettingCtrl) GetOne(c *gin.Context) {
	ctrl.DefaultCRUD.GetOne(c)
}

// Create 创建
//
//	@Summary		创建
//	@Description	创建
//	@Tags			Setting
//	@Param			setting	body		model.Setting	true	"model.Setting"
//	@Success		200		{object}	def.Response[int32]
//	@Router			/sys/Setting [post]
func (ctrl *SettingCtrl) Create(c *gin.Context) {
	ctrl.DefaultCRUD.Create(c)
}

// Update 更新
//
//	@Summary		更新数据
//	@Description	更新数据
//	@Tags			Setting
//	@Param			id		path		string			true	"Setting ID"
//	@Param			setting	body		model.Setting	true	"model.Setting"
//	@Success		200		{object}	def.Response[any]
//	@Router			/sys/Setting/:id [put]
func (ctrl *SettingCtrl) Update(c *gin.Context) {
	ctrl.DefaultCRUD.Update(c)
}

// Remove 删除
//
//	@Summary		删除
//	@Description	删除
//	@Tags			Setting
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			id	path		string	true	"Setting ID"
//	@Success		200	{object}	def.Response[any]
//	@Router			/sys/Setting/:id [delete]
func (ctrl *SettingCtrl) Remove(c *gin.Context) {
	ctrl.DefaultCRUD.Delete(c)
}
