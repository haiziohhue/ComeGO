package cmdScaner

import (
	"ComeGO/pkg/config"
	"ComeGO/pkg/logger/l"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"go.uber.org/zap"
)

// CmdStrategy 命令策略接口
type CmdStrategy interface {
	// Execute 执行命令
	Execute(arg ...string) error
	// Matched 匹配条件：命令必须匹配
	Matched(cmd string) bool
}
type NoArgCmdStrategy struct {
	CMD     string
	Handler func() error
}

func (s *NoArgCmdStrategy) Execute(arg ...string) error {
	return s.Handler()
}

func (s *NoArgCmdStrategy) Matched(cmd string) bool {
	return s.CMD == cmd
}

type NormalCmdStrategy struct {
	CMD     string
	Handler func(arg map[string]string) error
}

func (s *NormalCmdStrategy) Execute(arg ...string) error {
	argMap := make(map[string]string)
	lastarg := ""
	for _, part := range arg {
		if strings.HasPrefix(part, "-") {
			if argMap[lastarg] == "" {
				argMap[lastarg] = "true"
			}
			lastarg = strings.TrimPrefix(part, "-")
		} else {
			argMap[lastarg] = part
		}
	}
	if argMap[lastarg] == "" {
		argMap[lastarg] = "true"
	}
	return s.Handler(argMap)
}

// Matched 匹配条件：命令必须匹配
func (s *NormalCmdStrategy) Matched(cmd string) bool {
	return s.CMD == cmd
}

// IDCmdStrategy 匹配条件：命令必须匹配且参数数量为2（命令 + ID）
type IDCmdStrategy struct {
	CMD     string
	Handler func(id int, arg map[string]string) error
}

func (s *IDCmdStrategy) Execute(arg ...string) error {
	if len(arg) != 2 {
		return fmt.Errorf("ID命令格式错误，正确格式: %s <ID>", s.CMD)
	}
	id, err := strconv.Atoi(arg[1])
	if err != nil {
		return fmt.Errorf("无效的ID格式: %v", err)
	}
	argMap := make(map[string]string)
	lastarg := ""
	for _, part := range arg {
		if strings.HasPrefix(part, "-") {
			if argMap[lastarg] == "" {
				argMap[lastarg] = "true"
			}
			lastarg = strings.TrimPrefix(part, "-")
		} else {
			argMap[lastarg] = part
		}
	}
	if argMap[lastarg] == "" {
		argMap[lastarg] = "true"
	}
	return s.Handler(id, argMap)
}
func (s *IDCmdStrategy) Matched(cmd string) bool {
	return s.CMD == cmd
}

var strategies []CmdStrategy

func RegisterStrategy(strategy CmdStrategy) {
	strategies = append(strategies, strategy)
}

type CMDScaner struct {
	config *config.Config
	logger *zap.Logger
}

func (s *CMDScaner) Start() {
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		l.Info("=== 终端监听模式已启动 ===")
		for scanner.Scan() {
			input := strings.TrimSpace(scanner.Text())
			cmdParts := strings.Split(input, " ")
			for _, strategy := range strategies {
				if strategy.Matched(cmdParts[0]) {
					if err := strategy.Execute(cmdParts...); err != nil {
						l.Error("命令执行失败", zap.Error(err))
					}
					break
				}
			}
		}
	}()
}
func CMD(config *config.Config, logger *zap.Logger) *CMDScaner {
	if config.App.Env != "dev" || os.Getenv("CMD_ENABLE") != "1" {
		return nil
	}
	return &CMDScaner{
		config: config,
		logger: logger,
	}
}
