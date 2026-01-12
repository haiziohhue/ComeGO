//go:build wireinject
// +build wireinject

package wire

import (
	"ComeGO/app/api/internal/docs"
	"ComeGO/app/api/internal/entity"
	"ComeGO/app/api/internal/entity/gen"
	"ComeGO/pkg/identify"
	"ComeGO/pkg/provider"

	"github.com/gin-gonic/gin"
	"github.com/go-co-op/gocron/v2"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"github.com/swaggo/swag"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Application struct {
	Engine *gin.Engine
	DB     *gorm.DB
	Redis  *redis.Client
	Logger *zap.Logger
	swag.Spec
	identify.JwtHandler
	Schedule gocron.Scheduler
	OK       bool
	Q        *gen.Query
}

func InitializeApp(path string) (*Application, error) {
	wire.Build(
		provider.Pkg,
		entity.InjectDB,
		docs.DocsProvider,
		AutoProvider,
		wire.Struct(new(Application), "*"),
	)
	return &Application{}, nil
}
