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

type RoleCtrl struct {
	anno.Handler
	anno.DefaultCRUD[*model.Role]
	Logic system.RoleLogic
}

func (ctrl *RoleCtrl) Provider() wire.ProviderSet {
	return wire.NewSet(NewRole)
}

func NewRole(engine *gin.Engine, logic system.RoleLogic) RoleCtrl {
	Handler := anno.Handler{
		Prefix:     "/sys/Role",
		Permission: def.PlatformAdmin,
		Engine:     engine,
	}
	CRUD := anno.DefaultCRUD[*model.Role]{
		Logic: logic,
	}
	ctrl := RoleCtrl{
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
//	@Tags			Role
//	@Param			params	query		dto.QueryRoleCond	true	"查询参数"
//	@Success		200		{object}	def.ListResp[model.Role]
//	@Router			/sys/Role [get]
func (ctrl *RoleCtrl) List(c *gin.Context) {
	var req dto.QueryRoleCond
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
//	@Tags			Role
//	@Param			id		path		string	true	"Role ID"
//	@Success		200		{object}	def.Response[model.Role]
//	@Router			/sys/Role/:id [get]
func (ctrl *RoleCtrl) GetOne(c *gin.Context) {
	ctrl.DefaultCRUD.GetOne(c)
}

// Create 创建
//
//	@Summary		创建
//	@Description	创建
//	@Tags			Role
//	@Param			role	body		model.Role	true	"model.Role"
//	@Success		200		{object}	def.Response[int32]
//	@Router			/sys/Role [post]
func (ctrl *RoleCtrl) Create(c *gin.Context) {
	ctrl.DefaultCRUD.Create(c)
}

// Update 更新
//
//	@Summary		更新数据
//	@Description	更新数据
//	@Tags			Role
//	@Param			id		path		string		true	"Role ID"
//	@Param			role	body		model.Role	true	"model.Role"
//	@Success		200		{object}	def.Response[any]
//	@Router			/sys/Role/:id [put]
func (ctrl *RoleCtrl) Update(c *gin.Context) {
	ctrl.DefaultCRUD.Update(c)
}

// Remove 删除
//
//	@Summary		删除
//	@Description	删除
//	@Tags			Role
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			id	path		string	true	"Role ID"
//	@Success		200	{object}	def.Response[any]
//	@Router			/sys/Role/:id [delete]
func (ctrl *RoleCtrl) Remove(c *gin.Context) {
	ctrl.DefaultCRUD.Delete(c)
}
