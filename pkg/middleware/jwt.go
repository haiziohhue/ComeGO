package middleware

import (
	"ComeGO/pkg/def"
	"ComeGO/pkg/errs"
	"ComeGO/pkg/identify"
	"ComeGO/pkg/logger/l"
	"ComeGO/pkg/utils"
	"ComeGO/pkg/warp"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var jwtWhiteList = map[string][]string{
	"/swagger/*any": {http.MethodGet},
	"/favicon.ico":  {http.MethodGet},
	"/metrics":      {http.MethodGet},
	"/static/*any":  {http.MethodGet},
}

func NotJWT(method, path string) {
	if strings.HasPrefix(path, "//") {
		path, _ = strings.CutPrefix(path, "/")
	}
	l.Debug(fmt.Sprintf("add jwt white list: [%s] %s", method, path))
	jwtWhiteList[path] = append(jwtWhiteList[path], method)
}
func inJWTWhiteList(c *gin.Context) bool {
	flag := false
	path := c.FullPath()
	if jwtWhiteList[path] != nil {
		for _, s := range jwtWhiteList[path] {
			if s == c.Request.Method {
				flag = true
				break
			}
		}
	}
	l.Debug("jwt whitelist check", zap.Bool("stat", flag), zap.String("path", fmt.Sprintf("[%s]%s", c.Request.Method, path)))
	return flag
}

func JWT(store def.UserStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		if inJWTWhiteList(c) {
			c.Next()
			return
		}
		var token = c.GetHeader("Authorization")
		if token == "" {
			cookie, err := c.Cookie("access_token")
			if err == nil {
				token = cookie
			} else if value := c.Query("access_token"); value != "" {
				l.Debug(value)
				token = value
			} else {
				l.Info("未携带token, 访问被拒绝", zap.String("path", c.FullPath()))
				warp.Error(c, errs.New(errs.TokenInvalid))
				c.Abort()
				return
			}
		}
		if err := identify.JWT.IsInvalid(token); err != nil {
			l.Debug("token 验证错误", zap.Error(err), zap.String("token", token))
			warp.Error(c, errs.New(errs.TokenInvalid))
			c.Abort()
			return
		}
		claims, err := identify.JWT.ParseToken(token)
		if err != nil {
			l.Debug("token 解析错误", zap.Error(err), zap.String("token", token))
			warp.Error(c, errs.New(errs.TokenInvalid))
			c.Abort()
			return
		}

		if claims.ExpiresAt.Time.Unix() < time.Now().Unix() {
			l.Debug("token 已过期", zap.String("token", token))
			warp.Error(c, errs.New(errs.TokenExpired))
			c.Abort()
			return
		}
		user, err := store.GetUser(claims.SessionID)
		if err != nil {
			l.Debug("token 响应错误", zap.Error(err))
			warp.Error(c, errs.New(errs.TokenInvalid))
			c.Abort()
			return
		}
		cacheKey := fmt.Sprintf(def.UserCacheKey, claims.SessionID)
		c.Set(def.GinCacheKey, cacheKey)
		c.Set(def.GinSessionIDKey, claims.SessionID)
		utils.CtxSetUser(c, user)
		c.Next()
		go store.RefreshToken(claims.SessionID)
	}
}
