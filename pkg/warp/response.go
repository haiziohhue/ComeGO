package warp

import (
	"ComeGO/pkg/def"
	"ComeGO/pkg/errs"
	"ComeGO/pkg/logger/l"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func Success(c *gin.Context) {
	if c.GetBool("warp-warped") {
		value, exists := c.Get("warp-content")
		if exists {
			c.JSON(http.StatusOK, value)
			return
		}
	}
	c.Set("warp-warped", true)
	c.Set("warp-content", successObj())
	c.JSON(http.StatusOK, successObj())
}
func Resp[T any](c *gin.Context, data T) {
	if c.GetBool("warp-warped") {
		value, exists := c.Get("warp-content")
		if exists {
			c.JSON(http.StatusOK, value)
			return
		}
	}
	c.Set("warp-warped", true)
	c.Set("warp-content", successObjWithData(data))
	c.JSON(http.StatusOK, successObjWithData(data))
}
func File(c *gin.Context, data []byte, suffix string) {
	if c.GetBool("warp-warped") {
		value, exists := c.Get("warp-content")
		if exists {
			c.JSON(http.StatusOK, value)
			return
		}
	}
	// 生成文件名前缀
	prefix := uuid.NewString()
	if c.GetString("filename") != "" {
		prefix = c.GetString("filename")
	}
	c.Set("warp-warped", true)
	c.Set("warp-content", data)
	c.Header("Content-Disposition", "attachment; filename="+prefix+"."+suffix)
	l.Debug("context", zap.Any("warp-content", len(data)), zap.String("filename", prefix+"."+suffix))
	c.Data(http.StatusOK, http.DetectContentType(data), data)
}
func Error(c *gin.Context, err def.CustomErr) {
	l.Warn(err.Error(), zap.String("path", c.FullPath()), zap.Error(err))
	if c.GetBool("warp-warped") {
		value, exists := c.Get("warp-content")
		if exists {
			c.JSON(http.StatusOK, value)
			return
		}
	}
	c.Set("warp-warped", true)
	c.Set("warp-content", def.Response[any]{
		Code: int(err.Code),
		Msg:  err.Msg,
	})
	c.JSON(http.StatusOK, def.Response[any]{
		Code: int(err.Code),
		Msg:  err.Msg,
	})
	c.Abort()
}
func ErrorWithMsg(c *gin.Context, msg string) {
	err := errs.NewErr(fmt.Errorf(msg))
	Error(c, err)
}
func ErrorWithCode(c *gin.Context, errorType def.ErrorType) {
	err := errs.New(errorType)
	Error(c, err)
}
func successObj() def.Response[any] {
	return def.Response[any]{
		Code: 0,
		Msg:  "操作成功",
	}
}
func successObjWithData[T any](obj T) def.Response[T] {
	return def.Response[T]{
		Code: 0,
		Msg:  "操作成功",
		Data: obj,
	}
}
