package cmd

import (
	"ComeGO/app/api/internal/wire"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "select mode",
	Short: "modes",
	Long:  ` `,
	Run: func(cmd *cobra.Command, args []string) {
		app = wire.Builder(conf)
		switch mode {
		case "wire":
			GenerateProv()
		default:
			Server()
		}
	},
}

var app *wire.Application

var (
	mode string // 进入模式
	file string // 引用的文件
	conf string // 相关的配置文件
)

func SetApp(a *wire.Application) {
	app = a
}
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVarP(&mode, "mode", "m", "", "使用指令")
	rootCmd.Flags().StringVarP(&file, "file", "f", "", "指定文件地址")
	rootCmd.Flags().StringVarP(&conf, "config", "c", "", "配置文件")
}
