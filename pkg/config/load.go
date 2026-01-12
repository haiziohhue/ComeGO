package config

import (
	"fmt"

	"github.com/spf13/viper"
)

var Cfg Config // 全局配置实例

func ProvideConfig(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("配置文件失效: %v", err)
	}
	Cfg = cfg
	return &cfg, nil
}
