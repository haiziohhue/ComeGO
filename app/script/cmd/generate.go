package cmd

// 生成代码

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"

	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gen"
	"gorm.io/gorm"
)

func InitConfig(filePath string, moduleName string) YamlConfig {
	v := viper.New()
	v.SetConfigFile(filePath)
	yamlCfg := YamlConfig{}
	v.ReadInConfig()
	err := v.Unmarshal(&yamlCfg)
	if moduleName != "" {
		yamlCfg.App = moduleName
	} else if yamlCfg.App == "" {
		yamlCfg.App = "api"
	}
	if err != nil {
		panic(err)
	}
	return yamlCfg
}
func Generate(filePath string, onlySql bool) {
	cfg := InitConfig(filePath, "")
	generateDB(cfg)
	if onlySql {
		return
	}
	generateCRUDCode(cfg)
}

type YamlConfig struct {
	Project string // 模块名, 由于go内部无法获取go.mod的package名字, 从配置文件中获取
	App     string
	Dsn     string // 数据库
	DsnType string // 数据库类型
	Package map[string]struct {
		Prefix string
		Model  []struct {
			FileName string
			Desc     string
			Table    string
		}
	}
}
type TemplateConfig struct {
	ProjectName   string
	AppName       string
	PackageName   string
	ModuleName    string
	Desc          string
	Prefix        string
	TableName     string
	IDFieldName   string
	IDStructField string
	IDFieldType   string
	UtilsFunc     string
}

// IDFieldInfo 存储ID字段信息
type IDFieldInfo struct {
	FieldName   string
	StructField string
	FieldType   string
	UtilsFunc   string
}

// detectIDFieldInfo 检测模型的ID字段信息
// tableName: 数据库表名，如"survey_catalog"
// camelToSnake 将驼峰命名转换为下划线命名
func camelToSnake(s string) string {
	re := regexp.MustCompile(`([a-z0-9])([A-Z])`)
	return strings.ToLower(re.ReplaceAllString(s, "${1}_${2}"))
}

func detectIDFieldInfo(tableName string, appName string) IDFieldInfo {
	// 根据表名推断模型文件名
	modelFileName := camelToSnake(tableName) + ".gen.go"
	modelFilePath := filepath.Join("app", appName, "internal", "entity", "model", modelFileName)

	// 如果模型文件不存在，返回默认值
	if _, err := os.Stat(modelFilePath); os.IsNotExist(err) {
		fmt.Printf("数据模型不存在 table:%s ,modelFilePath:%s\n", tableName, modelFilePath)

		return IDFieldInfo{
			FieldName:   "id",
			StructField: "ID",
			FieldType:   "int64",
			UtilsFunc:   "GetId64",
		}
	}
	// 解析 Go 文件
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, modelFilePath, nil, parser.ParseComments)
	if err != nil {
		// 解析失败，返回默认值
		return IDFieldInfo{
			FieldName:   "id",
			StructField: "ID",
			FieldType:   "int64",
			UtilsFunc:   "GetId64",
		}
	}
	// 查找结构体定义
	for _, decl := range node.Decls {
		if genDecl, ok := decl.(*ast.GenDecl); ok && genDecl.Tok == token.TYPE {
			for _, spec := range genDecl.Specs {
				if typeSpec, ok := spec.(*ast.TypeSpec); ok {
					fmt.Println("typeSpec", typeSpec)
					if structType, ok := typeSpec.Type.(*ast.StructType); ok {
						fmt.Println("structType", structType)
						// 查找主键字段
						for index, field := range structType.Fields.List {
							fmt.Println("field", field)
							if index == 0 {
								tagValue := field.Tag.Value
								fmt.Printf("检查字段标签: %s\n", tagValue)
								// 检查是否包含primaryKey标签
								// 获取字段名
								fieldName := ""
								if len(field.Names) > 0 {
									fieldName = field.Names[0].Name
								}

								// 获取字段类型
								fieldType := ""
								if ident, ok := field.Type.(*ast.Ident); ok {
									fieldType = ident.Name
								}
								// 处理指针类型
								if starExpr, ok := field.Type.(*ast.StarExpr); ok {
									if ident, ok := starExpr.X.(*ast.Ident); ok {
										fieldType = ident.Name
									}
								}
								// 从 JSON 标签中获取字段名
								jsonFieldName := extractJSONFieldName(tagValue)
								if jsonFieldName == "" {
									jsonFieldName = strings.ToLower(fieldName)
								}
								// 确定 utils 函数
								utilsFunc := "GetId64" // 默认
								if fieldType == "int32" {
									utilsFunc = "GetId32"
								} else if fieldType == "string" {
									utilsFunc = "GetIdString"
								}
								return IDFieldInfo{
									FieldName:   jsonFieldName,
									StructField: fieldName,
									FieldType:   fieldType,
									UtilsFunc:   utilsFunc,
								}
							}
						}

					}
				}
			}
		}
	}

	// 未找到主键字段，返回默认值
	return IDFieldInfo{
		FieldName:   "id",
		StructField: "ID",
		FieldType:   "int64",
		UtilsFunc:   "GetId64",
	}
}

// extractJSONFieldName 从gorm标签中提取JSON字段名
func extractJSONFieldName(tagValue string) string {
	// 使用正则表达式提取 json 标签的值
	re := regexp.MustCompile(`json:"([^"]+)"`)
	matches := re.FindStringSubmatch(tagValue)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

func generateDB(cfg YamlConfig) {
	fmt.Printf("%v\n", cfg)
	dialector := mysql.New(mysql.Config{})
	if cfg.DsnType == "postgres" {
		dialector = postgres.Open(cfg.Dsn)
	} else {
		dialector = mysql.Open(cfg.Dsn)
	}
	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		panic(err)
	}

	g := gen.NewGenerator(gen.Config{
		OutPath:       filepath.Join("app", cfg.App, "internal", "entity", "gen"),
		Mode:          gen.WithDefaultQuery,
		FieldNullable: true,
	})
	if _, err := os.Stat(filepath.Join("app", cfg.App, "internal", "entity", "gen")); os.IsNotExist(err) {
		os.RemoveAll(filepath.Join("app", cfg.App, "internal", "entity", "gen"))
	}
	if _, err := os.Stat(filepath.Join("app", cfg.App, "internal", "entity", "model")); os.IsNotExist(err) {
		os.RemoveAll(filepath.Join("app", cfg.App, "internal", "entity", "model"))
	}
	g.WithTableNameStrategy(func(tableName string) string {
		if strings.HasSuffix(tableName, "_backup") {
			return ""
		}
		return tableName
	})
	g.WithOpts(gen.FieldNewTagWithNS("json", func(columnName string) string {
		parts := strings.Split(columnName, "_")
		for i := 1; i < len(parts); i++ {
			parts[i] = strings.Title(parts[i])
		}
		return strings.Join(parts, "")
	}))

	// 设置表名过滤策略，只生成指定前缀的表
	// 设置json tag的生成策略
	g.UseDB(db)
	var dataMap = map[string]func(gorm.ColumnType) (dataType string){
		"varchar(255)[]": func(columnType gorm.ColumnType) (dataType string) {
			if n, ok := columnType.Nullable(); ok && n {
				return "*[]string"
			}
			return "[]string"
		},
		"varchar[]": func(columnType gorm.ColumnType) (dataType string) {
			if n, ok := columnType.Nullable(); ok && n {
				return "*[]string"
			}
			return "[]string"
		},

		"varchar(255) []": func(columnType gorm.ColumnType) (dataType string) {
			if n, ok := columnType.Nullable(); ok && n {
				return "*[]string"
			}
			return "[]string"
		},

		"text[]": func(columnType gorm.ColumnType) (dataType string) {
			if n, ok := columnType.Nullable(); ok && n {
				return "*[]string"
			}
			return "[]string"
		},
		"int[]": func(columnType gorm.ColumnType) (dataType string) {
			if n, ok := columnType.Nullable(); ok && n {
				return "*[]int"
			}
			return "[]int"
		},
	}

	g.ApplyBasic(g.GenerateAllTable()...)
	g.WithDataTypeMap(dataMap)
	g.Execute()
}
func generateCRUDCode(cfg YamlConfig) {
	// 注册自定义函数
	funcMap := template.FuncMap{
		"title": func(s string) string {
			if len(s) == 0 {
				return s
			}
			return strings.ToUpper(s[:1]) + s[1:]
		},
	}
	templateRoot := filepath.Join("template")
	templates := loadTemplates(templateRoot, funcMap)
	outputDir := filepath.Join("app", cfg.App, "internal")
	os.MkdirAll(outputDir, 0755)
	for k, v := range cfg.Package {
		for _, item := range v.Model {
			idInfo := detectIDFieldInfo(item.Table, cfg.App)
			tempCfg := TemplateConfig{
				ProjectName: cfg.Project,
				AppName:     cfg.App,
				PackageName: k,
				ModuleName:  item.FileName,
				TableName:   item.Table,
				Desc:        item.Desc,
				Prefix:      v.Prefix,
				// ID字段信息
				IDFieldName:   idInfo.FieldName,
				IDStructField: idInfo.StructField,
				IDFieldType:   idInfo.FieldType,
				UtilsFunc:     idInfo.UtilsFunc,
			}
			files := []struct {
				tmplName   string
				outputPath string
			}{
				{"business.handler.tmpl", filepath.Join("handler", k, item.FileName+".go")},
				{"business.logic.tmpl", filepath.Join("logic", k, item.FileName+".go")},
				{"business.repo.tmpl", filepath.Join("repo", k, item.FileName+".go")},
			}
			for _, file := range files {
				fullPath := filepath.Join(outputDir, file.outputPath)
				generateFile(templates, file.tmplName, tempCfg, fullPath)
			}
		}
	}
	GenerateDTO(cfg)
}
func generateFile(templates map[string]*template.Template, tmplName string, data TemplateConfig, outputPath string) {
	if tmpl, ok := templates[tmplName]; ok {
		os.MkdirAll(filepath.Dir(outputPath), 0755)
		if _, err := os.Stat(outputPath); err == nil {
			fmt.Printf("文件已存在，跳过生成: %s\n", outputPath)
			return
		}
		f, err := os.Create(outputPath)
		if err != nil {
			panic("创建文件失败: " + err.Error())
		}
		defer f.Close()
		if err := tmpl.Execute(f, data); err != nil {
			panic("模板执行失败: " + err.Error())
		}
	} else {
		panic("模板不存在: " + tmplName)
	}
}

func loadTemplates(dir string, funcMap template.FuncMap) map[string]*template.Template {
	templates := make(map[string]*template.Template)

	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if !info.IsDir() && strings.HasSuffix(path, ".tmpl") {
			relPath, _ := filepath.Rel(dir, path)
			content, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("读取文件 %q 失败: %w", path, err)
			}
			tmpl := template.New(relPath).Funcs(funcMap)
			if tmpl, err = tmpl.Parse(string(content)); err != nil {
				return fmt.Errorf("解析模板 %q 失败: %w", path, err)
			}
			if tmpl.Tree == nil {
				return fmt.Errorf("模板 %q 生成空语法树", path)
			}
			templates[relPath] = tmpl
		}
		return nil
	})

	return templates
}
func GenerateDTO(config YamlConfig) {
	// 1. 定义目标文件路径
	targetFile := filepath.Join(".", "app", config.App, "internal", "entity", "dto", "SearchCond.go")

	// 2. 确保目录存在（0755 权限更合理）
	if err := os.MkdirAll(filepath.Dir(targetFile), 0755); err != nil {
		panic(fmt.Sprintf("创建目录失败: %v", err))
	}

	// 3. 初始化文件（如果不存在）
	var fileContent string
	// 读取现有文件内容（一次性读取，避免多次打开）
	content, err := os.ReadFile(targetFile)
	if err != nil {
		if os.IsNotExist(err) {
			// 初始化文件内容
			fileContent = fmt.Sprintf("package dto\n\nimport (\n\t\"%s/pkg/def\"\n)\n", config.Project)
		} else {
			panic(fmt.Sprintf("读取文件失败: %v", err))
		}
	} else {
		fileContent = string(content)
	}

	// 4. 遍历生成DTO结构（先在内存中拼接内容，减少文件IO）
	for _, pkg := range config.Package {
		for _, item := range pkg.Model {
			structName := fmt.Sprintf("Query%sCond", strings.Title(item.FileName))
			structCode := fmt.Sprintf("type %s struct {\n\tdef.ListReq\n}\n", structName)

			// 检查是否已存在，避免重复生成
			if strings.Contains(fileContent, fmt.Sprintf("type %s struct", structName)) {
				fmt.Printf("%s 已存在，跳过生成\n", structName)
				continue // 用continue跳过当前item，而非break（修复逻辑错误）
			}

			// 内存中拼接内容
			fileContent += structCode
		}
	}

	// 5. 一次性写入文件（全程只打开/关闭一次，彻底释放句柄）
	// 0664 权限更适合Windows，避免权限不足
	f, err := os.OpenFile(targetFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0664)
	if err != nil {
		panic(fmt.Sprintf("打开文件失败: %v", err))
	}
	// 显式关闭文件（关键！不用defer，立即释放）
	defer func() {
		if err := f.Close(); err != nil {
			log.Printf("关闭文件失败: %v", err)
		}
	}()

	// 写入内容
	writer := bufio.NewWriter(f)
	_, err = writer.WriteString(fileContent)
	if err != nil {
		panic(fmt.Sprintf("写入文件内容失败: %v", err))
	}
	// 强制刷新缓冲区，确保内容写入磁盘
	if err := writer.Flush(); err != nil {
		panic(fmt.Sprintf("刷新缓冲区失败: %v", err))
	}

	// 6. Windows特有的文件句柄释放（强制刷新）
	if err := f.Sync(); err != nil {
		log.Printf("同步文件到磁盘失败: %v", err)
	}

	fmt.Printf("✅ DTO文件生成完成: %s\n", targetFile)
}
