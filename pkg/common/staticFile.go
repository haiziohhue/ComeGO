package common

import (
	"ComeGO/pkg/def"
	"ComeGO/pkg/errs"
	"ComeGO/pkg/warp"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DefaultStaticHandler struct {
}

const (
	// 上传根目录（相对于 StaticBaseDir）
	uploadRootDir = "upload"
	// 日期格式：月-日（06-01 是 go 的参考时间格式，对应 MM-DD）
	dateFormat = "01-02"
)

func (ctrl *DefaultStaticHandler) Static(c *gin.Context) {
	filePath := c.Query("file")
	if filePath == "" {
		warp.Error(c, errs.New(errs.IllegalParam))
		return
	}
	cleanPath := filepath.Clean(filePath)
	if strings.HasPrefix(cleanPath, "..") {
		warp.Error(c, errs.New(errs.IllegalParam))
		return
	}
	fullPath := filepath.Join(def.StaticDir, cleanPath)
	c.File(fullPath)
}

func (ctrl *DefaultStaticHandler) Upload(c *gin.Context) {
	// 1. 从请求中获取上传的文件（form-data 中 key 为 "file"，可根据前端调整）
	fileHeader, err := c.FormFile("file")
	if err != nil {
		warp.Error(c, errs.NewErr(err))
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		warp.Error(c, errs.NewErr(err))
		return
	}
	defer file.Close()

	dateDir := time.Now().Format(dateFormat)
	targetDir := filepath.Join(def.StaticDir, uploadRootDir, dateDir)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		warp.Error(c, errs.NewErr(err))
		return
	}

	//fileName := fileHeader.Filename
	fileName := uuid.NewString()
	// 3.1 清理文件名（去除路径字符，防止客户端传入带路径的文件名）
	fileName = filepath.Base(fileName)
	if fileName == "" {
		warp.Error(c, errs.New(errs.IllegalParam))
		return
	}
	// 3.2 重名处理：如果文件已存在，添加时间戳后缀
	targetFilePath := filepath.Join(targetDir, fileName)
	// 4. 写入文件到目标路径
	dstFile, err := os.Create(targetFilePath)
	if err != nil {
		warp.Error(c, errs.NewErr(err))
		return
	}
	defer dstFile.Close()
	if _, err := io.Copy(dstFile, file); err != nil {
		warp.Error(c, errs.NewErr(err))
		return
	}
	relativePath := filepath.Join(uploadRootDir, dateDir, fileName)
	relativePath = strings.ReplaceAll(relativePath, "\\", "/")
	warp.Resp(c, relativePath)
}
