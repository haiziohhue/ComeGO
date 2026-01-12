package logger

import (
	"ComeGO/pkg/config"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	L  = zap.L()
	Sl = zap.S()
)

func NewLogger(conf *config.Config) *zap.Logger {
	// 确保日志目录存在
	logConf := conf.Log
	logDir := logConf.Dir
	if err := os.MkdirAll(logDir, 0755); err != nil {
		panic("failed to create log directory: " + err.Error())
	}

	location := time.FixedZone("CST", 8*60*60)
	encodeTimeFn := func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(t.In(location).Format("2006-01-02 15:04:05"))
	}
	HandleOldLatest(logDir)
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeTime:     encodeTimeFn,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
	// 创建不同级别的日志写入器
	infoWriter := zapcore.AddSync(&lumberjack.Logger{
		Filename:   filepath.Join(logDir, fmt.Sprintf("%s-latest.log", conf.App.Name)),
		MaxSize:    logConf.MaxSize, // MB
		MaxBackups: logConf.MaxBackups,
		MaxAge:     logConf.MaxAge, // days
		Compress:   logConf.Compress,
	})

	errorWriter := zapcore.AddSync(&lumberjack.Logger{
		Filename:   filepath.Join(logDir, fmt.Sprintf("%s-error.log", conf.App.Name)),
		MaxSize:    100,
		MaxBackups: 30,
		MaxAge:     30,
		Compress:   true,
	})
	level, err := zapcore.ParseLevel(logConf.Level)

	jsonEncoder := zapcore.NewJSONEncoder(encoderConfig)

	// 2. 新增易读格式的日志核心（仅控制台）
	consoleEncoder := zapcore.NewConsoleEncoder(zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeTime:     encodeTimeFn,
		EncodeLevel:    zapcore.CapitalColorLevelEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	})

	if err != nil {
		log.Println("配置文件的日志等级未生效, 使用Info等级")
		level = zapcore.InfoLevel
	}
	if conf.App.Env == "prod" {
		level = zapcore.InfoLevel
		core := zapcore.NewTee(
			zapcore.NewCore(
				jsonEncoder,
				zapcore.AddSync(infoWriter),
				zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
					return lvl >= level
				}),
			),
			zapcore.NewCore(
				jsonEncoder,
				zapcore.AddSync(errorWriter),
				zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
					return lvl >= zapcore.ErrorLevel
				}),
			),
		)
		L = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1), zap.AddStacktrace(zapcore.WarnLevel))
		Sl = L.Sugar()
		return L
	} else {
		// 开发环境：文件使用JSON格式，控制台使用易读格式
		core := zapcore.NewTee(
			zapcore.NewCore(
				jsonEncoder,
				zapcore.AddSync(infoWriter),
				zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
					return lvl >= level
				}),
			),
			zapcore.NewCore(
				consoleEncoder,
				zapcore.AddSync(os.Stdout),
				zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
					return lvl >= level
				}),
			),
			zapcore.NewCore(
				jsonEncoder,
				zapcore.AddSync(errorWriter),
				zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
					return lvl >= zapcore.ErrorLevel
				}),
			),
		)

		// 创建 Logger
		L = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1), zap.AddStacktrace(zapcore.WarnLevel))
		Sl = L.Sugar()
		return L
	}
}
func HandleOldLatest(logDir string) {
	// 处理 latest.log 文件
	latestLogPath := filepath.Join(logDir, "latest.log")
	if _, err := os.Stat(latestLogPath); err == nil {
		// 如果 latest.log 存在，重命名为日期格式
		dateStr := time.Now().Format("2006-01-02")
		archiveLogPath := filepath.Join(logDir, dateStr+".log")

		// 追加模式打开归档日志文件
		archiveFile, err := os.OpenFile(archiveLogPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			panic("failed to open archive log file: " + err.Error())
		}
		defer func(archiveFile *os.File) {
			err := archiveFile.Close()
			if err != nil {
				panic(err)
			}
		}(archiveFile)

		// 读取 latest.log 内容并写入归档文件
		latestContent, err := os.ReadFile(latestLogPath)
		if err != nil {
			panic("failed to read latest.log: " + err.Error())
		}

		if _, err := archiveFile.Write(latestContent); err != nil {
			panic("failed to write to archive log: " + err.Error())
		}

		// 删除旧的 latest.log
		if err := os.Remove(latestLogPath); err != nil {
			panic("failed to remove latest.log: " + err.Error())
		}
	}
}
