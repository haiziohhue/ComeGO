package server

import (
	"ComeGO/pkg/logger/l"
	"context"
	"fmt"
	"strings"

	"github.com/gin-contrib/sse"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// StreamProcessFunc 定义具体的业务流式处理函数
// onChunk 用于业务层向流中写入数据
// chunk: 数据片段
// end: 是否结束
// err: 是否发生错误
type StreamProcessFunc func(ctx context.Context, onChunk func(chunk string, end bool, err error)) error

// HandleSSE 基于官方包优化：用 sse.Encode 处理协议格式
func HandleSSE(c *gin.Context, process StreamProcessFunc) {
	c.Writer.Header().Set("Content-Type", sse.ContentType)
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeaderNow()
	var fullAnswer strings.Builder
	errChan := make(chan error, 1)
	doneChan := make(chan struct{})
	// 3. 核心修改：用 sse.Encode 替代手动拼接格式
	onChunk := func(chunk string, end bool, err error) {
		if err != nil {
			select {
			case errChan <- err:
			default:
			}
			return
		}

		if chunk != "" {
			if c.Writer == nil {
				l.Warn("响应流已关闭，无法写入数据", zap.String("chunk", chunk))
				return
			}
			if err := sse.Encode(c.Writer, sse.Event{Data: chunk}); err != nil {
				l.Error("SSE 编码失败", zap.Error(err))
				return
			}
			c.Writer.Flush()

			fullAnswer.WriteString(chunk)
		}

		if end {
			if c.Writer == nil {
				l.Warn("响应流已关闭，无法写入结束标记")
				return
			}
			if err := sse.Encode(c.Writer, sse.Event{Data: "[END]"}); err != nil {
				l.Error("SSE 结束标记编码失败", zap.Error(err))
				return
			}
			c.Writer.Flush()
			close(doneChan)
		}
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				l.Error("SSE Panic", zap.Any("panic", r))
				select {
				case errChan <- fmt.Errorf("internal server error"):
				default:
				}
			}
		}()

		if err := process(c.Request.Context(), onChunk); err != nil {
			select {
			case errChan <- err:
			default:
			}
		}
	}()

	select {
	case <-c.Request.Context().Done():
		l.Info("客户端断开 SSE 连接")
		return
	case <-doneChan:
		return
	case err := <-errChan:
		if c.Writer != nil {
			// 错误标记也用官方包编码
			if err2 := sse.Encode(c.Writer, sse.Event{Data: "[ERROR]" + err.Error()}); err2 != nil {
				l.Error("SSE 错误标记编码失败", zap.Error(err2))
				return
			}
			c.Writer.Flush()
		}
		l.Error("SSE 流式调用失败", zap.Error(err))
		return
	}
}
