package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "temp",
	Short: "modes",
	Long:  ` `,
	Run: func(cmd *cobra.Command, args []string) {
		switch mode {
		case "gen-sql":
			Generate(file, true)
		case "gen-crud":
			Generate(file, false)
		case "encrypt":
			EncryptPassword(password)
		case "create":
			create(appName, projectName)
		case "guide":
			GenerateGuide()
		default:
			GenerateGuide()
		}
	},
}
var (
	mode        string
	appName     string
	projectName string
	file        string
	conf        string
	password    string
)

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
	rootCmd.Flags().StringVarP(&password, "password", "p", "", "密码")
	rootCmd.Flags().StringVarP(&appName, "app", "a", "", "appName")
	rootCmd.Flags().StringVarP(&projectName, "project", "o", "", "projectName")
}
