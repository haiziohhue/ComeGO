package provider

import (
	"ComeGO/pkg/cache"
	"ComeGO/pkg/cmdScaner"
	pkgConf "ComeGO/pkg/config"
	"ComeGO/pkg/cron"
	"ComeGO/pkg/db"
	"ComeGO/pkg/identify"
	"ComeGO/pkg/logger"
	"ComeGO/pkg/server"

	"github.com/google/wire"
)

var Pkg = wire.NewSet(
	pkgConf.ProvideConfig,
	logger.NewLogger,
	cache.NewRedis,
	db.NewDataBase,
	cmdScaner.CMD,
	server.NewEngine,
	identify.NewJwt,
	cron.New,
)
