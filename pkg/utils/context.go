package utils

import (
	"ComeGO/pkg/def"
	"ComeGO/pkg/logger/l"
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	userKey = "token-user"
	infoKey = "token-user-info"
)

func CtxGetUser(c *gin.Context) *def.User {
	return get(userKey, c)
}
func MustCtxGetUser(c context.Context) def.User {
	if ctx, ok := c.(*gin.Context); ok {
		return *get(userKey, ctx)
	}
	panic("context 中没有 token-user")
}
func CtxSetUser(c *gin.Context, user def.User) {
	set(userKey, c, user)
}
func get(key string, c *gin.Context) *def.User {
	if c.Keys[key] == nil {
		l.Error(fmt.Sprintf("gin.context 中没有 %s", key),
			zap.String("path", c.FullPath()),
			zap.String("method", c.Request.Method),
			zap.String("token", c.GetHeader("Authorization")),
		)
		return nil
	}
	user, ok := c.Keys[key].(def.User)
	if !ok {
		l.Error(fmt.Sprintf("类型断言失败, 不存在 %s", key),
			zap.String("path", c.FullPath()),
			zap.String("method", c.Request.Method),
			zap.String("token", c.GetHeader("Authorization")),
		)
	}
	return &user
}
func set[T any](key string, c *gin.Context, data T) {
	c.Set(key, data)
}
