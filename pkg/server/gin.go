package server

import (
	"ComeGO/pkg/config"
	"ComeGO/pkg/def"
	"ComeGO/pkg/middleware"
	"strings"
	"time"

	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/swag"
	"go.uber.org/zap"
)

var prefix string

func NewEngine(conf *config.Config, logger *zap.Logger, store def.UserStore, spec swag.Spec) *gin.Engine {
	serverConf := conf.Server
	// ENV SET
	if conf.App.Env == "dev" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	if gin.Mode() == gin.DebugMode {
		setSwagger(r, spec)
	}
	// LOGGER
	r.Use(ginzap.GinzapWithConfig(logger, &ginzap.Config{
		TimeFormat: time.DateTime,
		UTC:        false,
		SkipPaths:  []string{"/metrics", "/client/media/minio/public"},
	}))
	// Prometheus
	//r.Use(middleware.PrometheusMiddleware())
	//r.GET("/metrics", gin.BasicAuth(gin.Accounts{
	//	"prometheus": conf.Server.PrometheusPwd,
	//}), gin.WrapH(promhttp.Handler()))
	
	// RECOVER
	r.Use(ginzap.RecoveryWithZap(logger, true))
	// CORS
	r.Use(middleware.CORS)
	// JWT
	r.Use(middleware.JWT(store))

	// PREFIX
	if !strings.HasPrefix(serverConf.Prefix, "/") {
		serverConf.Prefix = "/" + serverConf.Prefix
	}
	prefix = serverConf.Prefix
	// SWAGGER

	return r
}

func setSwagger(r *gin.Engine, spec swag.Spec) {
	if config.Cfg.Server.Prefix != "/" {
		spec.BasePath = config.Cfg.Server.Prefix
	}
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler,
		ginSwagger.URL("/swagger/doc.json"),
		ginSwagger.DefaultModelsExpandDepth(-1)))
}
