package banner

import (
	"ComeGO/pkg/config"
	"fmt"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

func init() {
	os.Setenv("INIT_TIME", strconv.FormatInt(time.Now().Unix(), 10))
}
func PrintBanner(c config.Config) {
	buildTime := time.Now()

	startTime := os.Getenv("MAKEFILE_BUILD_START_UNIX")
	initTime := os.Getenv("INIT_TIME")
	if startTime != "" {
		startTimeUnix, err := strconv.ParseInt(startTime, 10, 64)
		if err != nil {
			panic("时间变量获取错误")
		}
		buildTime = time.Unix(startTimeUnix, 0)
	} else if initTime != "" {
		startTimeUnix, err := strconv.ParseInt(initTime, 10, 64)
		if err != nil {
			panic("时间变量获取错误")
		}
		buildTime = time.Unix(startTimeUnix, 0)
	} else {
		buildInfo, _ := debug.ReadBuildInfo()
		for _, setting := range buildInfo.Settings {
			if setting.Key == "vcs.time" {
				buildTime, _ = time.Parse(time.RFC3339, setting.Value)
				break
			}
		}
	}
	consoleBanner := strings.Builder{}
	consoleBanner.WriteString(strings.Repeat("=", 40))
	consoleBanner.WriteString("\n")
	consoleBanner.WriteString(fmt.Sprintf("项目名称:%s\n", c.App.Name))
	if c.Log.Level == "debug" {
		if c.Database.Driver == "postgres" {
			consoleBanner.WriteString(fmt.Sprintf("数据库\t:%s\n", postgresDsnParse(c.Database.DSN)))
		} else {
			consoleBanner.WriteString(fmt.Sprintf("数据库\t:%s\n", mysqlDsnParse(c.Database.DSN)))
		}
		consoleBanner.WriteString(fmt.Sprintf("redis\t:%s\n", c.Redis.Addr))
		consoleBanner.WriteString(fmt.Sprintf("接口文档:http://localhost:%d/swagger/index.html\n", c.Server.Port))
	}
	consoleBanner.WriteString(fmt.Sprintf("访问地址:http://localhost:%d\n", c.Server.Port))
	consoleBanner.WriteString(fmt.Sprintf("构建时间:%s\n", time.Now().Format("2006-01-02 15:04:05")))
	consoleBanner.WriteString(fmt.Sprintf("构建耗时:%s\n", time.Since(buildTime)))
	consoleBanner.WriteString(strings.Repeat("=", 40))
	consoleBanner.WriteString("\n")
	fmt.Println(consoleBanner.String())
	select {}
}
func postgresDsnParse(dsn string) string {
	var mapper = map[string]string{}
	part := strings.Split(dsn, " ")
	for _, str := range part {
		splitStr := strings.Split(str, "=")
		if len(splitStr) != 2 {
			continue
		}
		mapper[splitStr[0]] = splitStr[1]
	}
	return fmt.Sprintf("%s:%s@%s:%s/%s", mapper["user"], mapper["password"], mapper["host"], mapper["port"], mapper["dbname"])
}
func mysqlDsnParse(dsn string) string {
	atIdx := strings.Index(dsn, "@")
	colonIdx := strings.Index(dsn, ":")
	if colonIdx == -1 || atIdx == -1 || colonIdx >= atIdx {
		return dsn
	}
	return dsn[:colonIdx] + ":******" + dsn[atIdx:]
}
