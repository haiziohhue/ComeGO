package cmd

import (
	"ComeGO/pkg/banner"
	"ComeGO/pkg/config"
	"fmt"
	"os"

	"go.uber.org/zap"
)

func Server() {
	port := ":8080"
	if config.Cfg.Server.Port != 0 {
		port = fmt.Sprintf(":%d", config.Cfg.Server.Port)
	}
	go func() {
		err := app.Engine.Run(port)
		if err != nil {
			app.Logger.Error("启动失败", zap.Error(err))
			os.Exit(1)
		}
	}()
	banner.PrintBanner(config.Cfg)
}
