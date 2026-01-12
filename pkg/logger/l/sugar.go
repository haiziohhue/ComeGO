package l

import (
	"ComeGO/pkg/logger"
	"fmt"
	"strings"

	"go.uber.org/zap"
)

func Sugar() *zap.SugaredLogger {
	return logger.Sl
}
func Default() *zap.Logger {
	return logger.L
}
func Debug(msg string, filed ...zap.Field) {
	logger.L.Debug(msg, filed...)
}

func Info(msg string, filed ...zap.Field) {
	logger.L.Info(msg, filed...)
}

func Infof(msg string, a ...any) {
	// 未知错误, chromedp会报json解析错误但是能运行
	str := fmt.Sprintf(msg, a...)
	if strings.Contains(str, "could not unmarshal event: json: cannot unmarshal JSON string into Go network.CookiePartitionKey within \"/cookiePartitionKey\"") {
		return
	}
	logger.L.Info(str)
}

func Warn(msg string, filed ...zap.Field) {
	logger.L.Warn(msg, filed...)
}

func Error(msg string, filed ...zap.Field) {
	logger.L.Error(msg, filed...)
}

// Errorf Arguments are handled in the manner of [fmt.Printf].
func Errorf(format string, a ...any) {
	logger.L.Error(fmt.Sprintf(format, a...))
}
func Fatal(msg string, filed ...zap.Field) {
	logger.L.Fatal(msg, filed...)
}

type DefaultLogger interface {
	Debug(msg string, args ...any)
	Error(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
}
type customDefaultLogger struct {
	*zap.Logger
}

func NewDefaultLogger(logger *zap.Logger) DefaultLogger {
	return &customDefaultLogger{
		Logger: logger,
	}
}
func (l *customDefaultLogger) Info(msg string, args ...any) {
	anyZap := make([]zap.Field, 0)
	for _, arg := range args {
		anyZap = append(anyZap, zap.Any("args", arg))
	}
	l.Logger.Sugar().Info(msg, anyZap)
}

func (l *customDefaultLogger) Warn(msg string, args ...any) {
	anyZap := make([]zap.Field, 0)
	for _, arg := range args {
		anyZap = append(anyZap, zap.Any("args", arg))
	}
	l.Logger.Sugar().Warn(msg, anyZap)
}

func (l *customDefaultLogger) Debug(msg string, args ...any) {
	anyZap := make([]zap.Field, 0)
	for _, arg := range args {
		anyZap = append(anyZap, zap.Any("args", arg))
	}
	l.Logger.Sugar().Debug(msg, anyZap)
}
func (l *customDefaultLogger) Error(msg string, args ...any) {
	anyZap := make([]zap.Field, 0)
	for _, arg := range args {
		anyZap = append(anyZap, zap.Any("args", arg))
	}
	l.Logger.Sugar().Error(msg, anyZap)
}
