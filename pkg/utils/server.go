package utils

import (
	"ComeGO/pkg/errs"
	"ComeGO/pkg/logger/l"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetId32(c *gin.Context) (int32, error) {
	idStr, exist := c.Params.Get("id")
	if !exist {
		return 0, errs.New(errs.IllegalParam)
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, errs.New(errs.IllegalParam)
	}
	return int32(id), nil
}

func GetId64(c *gin.Context) (int64, error) {
	idStr, exist := c.Params.Get("id")
	if !exist {
		return 0, errs.New(errs.IllegalParam)
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, errs.New(errs.IllegalParam)
	}
	return id, nil
}
func GetUUID(c *gin.Context) (string, error) {
	idStr, exist := c.Params.Get("id")
	if !exist {
		return "", errs.New(errs.IllegalParam)
	}
	return idStr, nil
}
func GetQueryUUID(c *gin.Context) (string, error) {
	idStr := c.Query("id")
	l.Debug(idStr)
	if idStr == "" {
		return "", errs.New(errs.IllegalParam)
	}
	return idStr, nil
}
