package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/charmbracelet/huh"
)

// 定义主菜单的选项常量
const (
	ActionCreate        = "create"
	ActionUpdateSQL     = "update_sql"
	ActionGenCRUD       = "gen_crud"
	ActionNewComponent  = "new_component"
	ActionUpdateSwagger = "update_swagger"
	ActionGenConfigYaml = "gen_config_yaml"
	ActionGenCRUDYaml   = "gen_crud_yaml"
	ActionUpdateDeps    = "update_deps"
)

// GenerateGuide 是生成向导的主入口函数
// 流程：
// 1. 显示主菜单让用户选择操作类型。
// 2. 根据选择的操作类型，构建并运行相应的表单 (Form)。
// 3. 收集用户输入的数据。
// 4. 调用对应的业务处理函数。
func GenerateGuide() {
	var action string

	// ---------------------------------------------------------
	// 第一步：主菜单
	// 使用 Select 组件让用户选择要执行的任务
	// ---------------------------------------------------------
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("请选择操作 (Select an operation)").
				Options(
					huh.NewOption("创建模块脚手架 (Create Module Scaffold)", ActionCreate),
					huh.NewOption("更新 SQL (Update SQL)", ActionUpdateSQL),
					huh.NewOption("生成 CRUD 模板 (Generate CRUD Template)", ActionGenCRUD),
					huh.NewOption("生成新组件 (Generate New Component)", ActionNewComponent),
					huh.NewOption("生成配置文件样板 (Generate Config Example)", ActionGenConfigYaml),
					huh.NewOption("生成 CRUD 模板样板 (Generate CRUD Example)", ActionGenCRUDYaml),
					huh.NewOption("更新依赖 (Update Dependencies)", ActionUpdateDeps),
					huh.NewOption("更新 Swagger", ActionUpdateSwagger),
				).
				Value(&action), // 将用户选择的值绑定到 action 变量
		),
	)

	err := form.Run()
	if err != nil {
		fmt.Println("操作已取消:", err)
		return
	}

	// ---------------------------------------------------------
	// 第二步：根据选择执行子流程
	// ---------------------------------------------------------
	switch action {
	case ActionCreate:
		// 流程：创建模块脚手架
		// 输入：项目名称、模块名称
		// 确认：是否继续后续生成流程
		var (
			projectName = "ComeGO" // 默认值
			moduleName  = "api"    // 默认值
			next        = "skip"
		)

		err := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("项目名称? (Project Name)").
					Description("请输入项目的名称").
					Value(&projectName), // 绑定并显示默认值

				huh.NewInput().
					Title("模块名称? (Module Name)").
					Description("请输入模块的名称").
					Value(&moduleName),
			),
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("是否继续生成 SQL 或 CRUD?").
					Description("以当前模块名和项目名开始后续流程").
					Options(huh.NewOption("仅 SQL 生成", "SQL"), huh.NewOption("CRUD 生成", "CRUD"), huh.NewOption("跳过", "skip")).
					Value(&next),
			),
		).Run()

		if err != nil {
			return
		}

		// 调用对应的处理函数
		Create(projectName, moduleName, next)

	case ActionUpdateSQL:
		// 流程：更新 SQL
		// 选项：模块名称（扫描获得）、数据库类型
		// 输入：DSN 连接串
		var (
			moduleName string
			dbType     string
			dsn        string
		)

		// 获取模块列表选项
		moduleOptions := getModuleOptions()

		err := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("模块名称? (Module Name)").
					Options(moduleOptions...).
					Value(&moduleName),

				huh.NewSelect[string]().
					Title("数据库类型? (Database Type)").
					Options(
						huh.NewOption("PostgreSQL", "postgres"),
						huh.NewOption("MySQL", "mysql"),
					).
					Value(&dbType),

				huh.NewInput().
					Title("DSN (Data Source Name)").
					Placeholder("user:pass@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4").
					Value(&dsn),
			),
		).Run()

		if err != nil {
			return
		}

		GenerateSQL(moduleName, dbType, dsn)

	case ActionGenCRUD:
		// 流程：生成 CRUD 模板
		// 选项：模块名称
		// 输入：YAML 配置文件路径
		var (
			moduleName string
			yamlPath   string
		)

		moduleOptions := getModuleOptions()

		err := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("模块名称? (Module Name)").
					Options(moduleOptions...).
					Value(&moduleName),

				huh.NewInput().
					Title("YAML 文件路径").
					Placeholder("./crud.yaml").
					Value(&yamlPath),
			),
		).Run()

		if err != nil {
			return
		}

		GenerateCRUD(moduleName, yamlPath)

	case ActionNewComponent:
		// 流程：生成新组件
		// 选项：模块名称
		// 输入：组件名称
		// 多选：组件类型 (Handler, Logic, Repo)
		var (
			moduleName    string
			componentName string
			compTypes     []string
		)

		moduleOptions := getModuleOptions()

		err := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("模块名称? (Module Name)").
					Options(moduleOptions...).
					Value(&moduleName),

				huh.NewInput().
					Title("组件名称? (Component Name)").
					Description("例如: User, Order").
					Value(&componentName),

				huh.NewMultiSelect[string]().
					Title("生成哪些部分?").
					Options(
						huh.NewOption("Handler", "handler").Selected(true),
						huh.NewOption("Logic", "logic").Selected(true),
						huh.NewOption("Repo", "repo").Selected(true),
					).
					Value(&compTypes),
			),
		).Run()

		if err != nil {
			return
		}

		// 这里我们需要遍历多选结果，或者将 slice 传给处理函数
		// 为了符合题目要求的入参形式，这里做一个适配
		GenerateNewComponent(moduleName, componentName, compTypes)

	case ActionGenConfigYaml:
		// 流程：生成配置文件样板
		GenerateYaml("config.example.yaml")

	case ActionGenCRUDYaml:
		// 流程：生成 CRUD 模板样板
		GenerateYaml("crud.example.yaml")

	case ActionUpdateDeps:
		var moduleName string
		moduleOptions := getModuleOptions()

		err := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("模块名称? (Module Name)").
					Options(moduleOptions...).
					Value(&moduleName),
			),
		).Run()
		if err != nil {
			return
		}
		UpdateProvide(moduleName)
	case ActionUpdateSwagger:
		var moduleName string
		moduleOptions := getModuleOptions()
		err := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("模块名称? (Module Name)").
					Options(moduleOptions...).
					Value(&moduleName),
			),
		).Run()
		if err != nil {
			return
		}
		UpdateSwagger(moduleName)
	}
}

// ---------------------------------------------------------
// 辅助函数
// ---------------------------------------------------------

// getModuleOptions 模拟扫描 ./app 目录下的文件名，作为模块选项
// 排除 ./app/script
func getModuleOptions() []huh.Option[string] {
	var options []huh.Option[string]

	// 尝试读取 ./app 目录
	entries, err := os.ReadDir("./app")
	if err != nil {
		panic(err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			name := entry.Name()
			// 排除 script 目录
			if name == "script" {
				continue
			}
			options = append(options, huh.NewOption(name, name))
		}
	}

	if len(options) == 0 {
		options = append(options, huh.NewOption("default", "default"))
	}
	return options
}

// ---------------------------------------------------------
// 业务逻辑处理函数 (Stub functions)
// 这些函数仅打印入参，代表实际的业务逻辑入口
// ---------------------------------------------------------

func UpdateSwagger(module string) {
	err := exec.Command("go", "generate", fmt.Sprintf("./app/%s/main.go", module)).Run()
	if err != nil {
		panic(err)
	}
}

// Create 创建模块脚手架
func Create(projectName, moduleName string, nextSteps string) {
	create(moduleName, projectName)
	switch nextSteps {
	case "SQL":
		var (
			dbType string
			dsn    string
		)
		err := huh.NewForm(huh.NewGroup(
			huh.NewSelect[string]().
				Title("数据库类型? (Database Type)").
				Options(
					huh.NewOption("PostgreSQL", "postgres"),
					huh.NewOption("MySQL", "mysql"),
				).
				Value(&dbType),
			huh.NewInput().
				Title("DSN (Data Source Name)").
				Placeholder("user:pass@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4").
				Value(&dsn),
		))
		if err != nil {
			panic(err)
		}
		GenerateSQL(moduleName, dbType, dsn)
	case "CRUD":
		var (
			yamlPath = "./crud.yaml"
		)
		err := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("YAML 文件路径").
					Placeholder("./crud.yaml").
					Value(&yamlPath),
			),
		).Run()
		if err != nil {
			panic(err)
		}
		GenerateCRUD(moduleName, yamlPath)
	default:
		return
	}
}

// GenerateSQL 更新 SQL
func GenerateSQL(module, dbType, dsn string) {
	generateDB(YamlConfig{App: module, Dsn: dsn, DsnType: dbType})
}

// GenerateCRUD 生成 CRUD 代码
func GenerateCRUD(module, yamlPath string) {
	generateDB(InitConfig(yamlPath, module))
	generateCRUDCode(InitConfig(yamlPath, module))
	UpdateProvide(module)
	//time.Sleep(2 * time.Second)
	UpdateSwagger(module)
}

// GenerateNewComponent 生成新组件
// 注意：原需求是 "多选生成哪一个"，这里接收入参为 slice
func GenerateNewComponent(module, component string, types []string) {
	fmt.Printf("\n[执行] 生成组件 -> 模块: %s, 组件名: %s, 包含部分: %v\n", module, component, types)
}

// GenerateYaml 生成样板文件 (Config 或 CRUD)
func GenerateYaml(fileType string) {
	config := `app:
  name: "ComeGO"
  version: "1.0.0"
  # dev/stage/prod, 目前仅区分是否dev
  env: "dev"
server:
  port: 8080
  prefix: "/"
  read_timeout: 30s
  write_timeout: 30s
database:
  # mysql/postgres
  driver: "postgres"
  # mysql的dsn: root@localhost:3306/dbname?charset=utf8mb4&parseTime=True&loc=Local"
  dsn: "host=127.0.0.1 user=postgres password=postgres dbname=postgres port=5432 sslmode=disable TimeZone=Asia/Shanghai"
  max_open_conns: 100
  max_idle_conns: 20
  conn_max_lifetime: 300s
log:
  # debug/info/warn/error/fatal/panic
  level: "debug"
  dir: "./logs"
  # 以 MB 为单位
  max_size: 100
  # 最大保存天数
  max_backups: 7
  # 最大保存文件数
  max_age: 30
  # 是否压缩
  compress: true
redis:
  # redis 地址
  addr: "localhost:6173"
  # 密码
  password: 
  #  db
  db: 0
jwt:
  secret: ComeGoSecret
  expire: 6h
  issuer: "ComeGO API"
`
	crud := `# 包名 默认值ComeGO
Project: ComeGO
# app名, app/%s/main.go
App: api
# mysql/postgres
dsnType: "postgres"
# mysql的dsn: root@localhost:3306/dbname?charset=utf8mb4&parseTime=True&loc=Local"
dsn: "host=127.0.0.1 user=postgres password=postgres dbname=postgres port=5432 sslmode=disable TimeZone=Asia/Shanghai"
# 生成的相关模块
package:
  # 模块文件名 ./app/api/internal/{handler,logic,repo}/system
  system:
    # 路由前缀
    Prefix: sys
    # 内容
    Model:
      # 文件名, ./app/api/internal/{handler,logic,repo}/system/user.go
      - FileName: user
        # swagger 里的描述
        Desc: 用户
        # 对应的表名, model为sql生成的 ./app/api/internal/entity/model/ 里对应模型的名字
        Table: User
      - FileName: role
        Desc: 角色
        Table: Role
      - FileName: setting
        Desc: 设定
        Table: Setting
  blog:
    Prefix: blog
    Model:
      - FileName: article
        Desc: 文章
        Table: Article
      - FileName: comment
        Desc: 评论
        Table: Comment
`
	if fileType == "config.example.yaml" {
		os.Create(fmt.Sprintf("./config/%s", fileType))
		os.WriteFile(fmt.Sprintf("./config/%s", fileType), []byte(config), 0644)
	} else {
		os.Create(fmt.Sprintf("./config/%s", fileType))
		os.WriteFile(fmt.Sprintf("./config/%s", fileType), []byte(crud), 0644)
	}
}

// UpdateProvide 更新依赖 (Wire/Provide)
func UpdateProvide(module string) {

	// 生成依赖
	genCommand := exec.Command("go", "run", fmt.Sprintf("./app/%s/main.go", module), "-m", "wire")
	fmt.Println(fmt.Sprintf("生成 %s 的依赖文件中: %s", module, genCommand.String()))
	if err := genCommand.Run(); err != nil {
		panic(err)
	}
	wireCommand := exec.Command("go", "generate", fmt.Sprintf("./app/%s/internal/wire/wire_gen.go", module))
	fmt.Println(fmt.Sprintf("注入 %s 的 wire 依赖: %s", module, wireCommand.String()))
	// 生成 wire
	if err := wireCommand.Run(); err != nil {
		panic(err)
	}
}
