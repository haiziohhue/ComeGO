package anno

import (
	"ComeGO/pkg/config"
	"ComeGO/pkg/def"
	"ComeGO/pkg/errs"
	"ComeGO/pkg/logger/l"
	"ComeGO/pkg/middleware"
	"ComeGO/pkg/warp"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm/schema"
)

type Handler struct {
	Component
	EndPoint
	Anno       Anno
	Engine     *gin.Engine
	routers    []def.Router
	Prefix     string
	Permission string
	// 如果不需要JWT, 则是可以任意调用
	NotJWT bool
	// 不鉴权, 游客可调用
	NotPerm bool
}

func NewHandler(
	r *gin.Engine,
	prefix string) Handler {
	return Handler{
		Engine: r,
		Prefix: prefix,
	}
}
func (h *Handler) GetRouters() []def.Router {
	return h.routers
}
func (h *Handler) GET(path string, handlerFunc gin.HandlerFunc) {
	h.Default(http.MethodGet, path, handlerFunc)
}
func (h *Handler) POST(path string, handlerFunc gin.HandlerFunc) {
	h.Default(http.MethodPost, path, handlerFunc)
}
func (h *Handler) PUT(path string, handlerFunc gin.HandlerFunc) {
	h.Default(http.MethodPut, path, handlerFunc)
}
func (h *Handler) DELETE(path string, handlerFunc gin.HandlerFunc) {
	h.Default(http.MethodDelete, path, handlerFunc)
}
func (h *Handler) Default(method string, path string, handlerFunc gin.HandlerFunc) {
	h.Custom(def.Router{
		Method:       method,
		RelativePath: path,
		NotPerm:      h.NotPerm,
		NotJWT:       h.NotJWT,
		Permission:   h.Permission,
		Handlers:     []gin.HandlerFunc{handlerFunc},
	})
}
func (h *Handler) Custom(router def.Router) {
	h.routers = append(h.routers, router)
}
func (h *Handler) Register() {
	routePath := config.Cfg.Server.Prefix
	if !strings.HasSuffix(h.Prefix, "/") {
		routePath += "/"
	}
	routePath += h.Prefix
	g := h.Engine.Group(routePath)

	// 构建中间件路径，避免双斜杠问题
	middlewarePath := config.Cfg.Server.Prefix
	if !strings.HasSuffix(config.Cfg.Server.Prefix, "/") {
		middlewarePath += "/"
	}
	middlewarePath += h.Prefix

	for _, item := range h.GetRouters() {
		handlers := make([]gin.HandlerFunc, 0)
		if item.NotJWT {
			middleware.NotJWT(item.Method, middlewarePath+item.RelativePath)
		}
		if item.NotPerm || item.Permission == "" {
			middleware.NotPerm(item.Method, middlewarePath+item.RelativePath)
		} else {
			handlers = append(handlers, middleware.WithPerm(item.Permission))
		}
		handlers = append(handlers, item.Handlers...)
		g.Handle(item.Method, item.RelativePath, handlers...)
	}
}

type DefaultCRUD[T schema.Tabler] struct {
	Logic ICRUDLogic[T]
}

func (h *DefaultCRUD[T]) GetOne(c *gin.Context) {
	param := c.Param("id")
	if param == "" {
		warp.Error(c, errs.New(errs.IllegalParam))
		return
	}
	one, err := h.Logic.GetOne(c, param)
	if err != nil {
		l.Warn("请求失败", zap.Error(err))
		warp.Error(c, errs.New(errs.NotFoundData))
		return
	}
	warp.Resp(c, one)
}
func (h *DefaultCRUD[T]) Create(c *gin.Context) {
	var body T
	err := c.ShouldBind(&body)
	if err != nil {
		l.Warn("请求失败", zap.Error(err))
		warp.Error(c, errs.New(errs.IllegalParam))
		return
	}
	err = h.Logic.Insert(c, body)
	if err != nil {
		l.Warn("请求失败", zap.Error(err))
		warp.Error(c, errs.New(errs.IllegalParam))
		return
	}
	warp.Success(c)
}
func (h *DefaultCRUD[T]) Update(c *gin.Context) {
	param := c.Param("id")
	if param == "" {
		warp.Error(c, errs.New(errs.IllegalParam))
		return
	}
	var body T
	err := c.ShouldBind(&body)
	if err != nil {
		l.Warn("请求失败", zap.Error(err))
		warp.Error(c, errs.New(errs.IllegalParam))
	}
	err = h.Logic.Update(c, param, body)
	if err != nil {
		l.Warn("请求失败", zap.Error(err))
		warp.Error(c, errs.New(errs.IllegalParam))
		return
	}
	warp.Success(c)
}
func (h *DefaultCRUD[T]) Delete(c *gin.Context) {
	param := c.Param("id")
	if param == "" {
		warp.Error(c, errs.New(errs.IllegalParam))
		return
	}
	err := h.Logic.Delete(c, param)
	if err != nil {
		l.Warn("请求失败", zap.Error(err))
		warp.Error(c, errs.New(errs.IllegalParam))
		return
	}
}
