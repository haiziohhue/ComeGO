package middleware

import (
	"ComeGO/pkg/config"
	"ComeGO/pkg/errs"
	"ComeGO/pkg/logger/l"
	"ComeGO/pkg/utils"
	"ComeGO/pkg/warp"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var permWhiteList = map[string][]string{}

func NotPerm(method, path string) {
	if strings.HasPrefix(path, "//") {
		path, _ = strings.CutPrefix(path, "/")
	}
	l.Debug(fmt.Sprintf("add not prem whitelist: [%s] %s", method, path))
	permWhiteList[path] = append(permWhiteList[path], method)
}
func inPermWhiteList(c *gin.Context) bool {
	flag := false
	path := c.FullPath()
	if permWhiteList[path] != nil {
		for _, s := range permWhiteList[path] {
			if s == c.Request.Method {
				flag = true
				break
			}
		}
	}
	l.Debug("perm whitelist check", zap.Bool("stat", flag), zap.String("path", path))
	return flag
}
func WithPerm(roleKey string) gin.HandlerFunc {
	if config.Cfg.Server.DisablePermCheck {
		return func(c *gin.Context) {
			c.Next()
		}
	}
	return func(c *gin.Context) {

		if inJWTWhiteList(c) {
			c.Next()
			return
		}
		if inPermWhiteList(c) {
			c.Next()
			return
		}
		user := utils.CtxGetUser(c)
		if user == nil {
			warp.Error(c, errs.New(errs.TokenInvalid))
			c.Abort()
			return
		}
		flag := false
		for _, permission := range user.Permission {
			if permission == roleKey {
				flag = true
				break
			}
		}
		if flag {
			c.Next()
		} else {
			warp.Error(c, errs.New(errs.NotPermission))
			c.Abort()
			return
		}
	}
}
