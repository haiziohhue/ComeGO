package wire

import (
	"ComeGO/pkg/logger/l"
	"os"

	"go.uber.org/zap"
)

func Builder(configPath string) *Application {
	configEnv := os.Getenv("CFG_PATH")
	if configEnv != "" {
		configPath = configEnv
	}
	if configPath == "" {
		configPath = "config/config.yaml"
	}
	app, err := InitializeApp(configPath)
	if err != nil {
		l.Fatal("启动应用失败", zap.Error(err))
	}
	return app
}
