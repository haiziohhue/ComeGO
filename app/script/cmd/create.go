package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

func create(appName, projectName string) {
	var TargetMap = map[string]string{
		"cmd.generate.tmpl":               "./app/%s/cmd/generate.go",
		"cmd.root.tmpl":                   "./app/%s/cmd/root.go",
		"cmd.scripts.tmpl":                "./app/%s/cmd/scripts.go",
		"cmd.server.tmpl":                 "./app/%s/cmd/server.go",
		"internal.repo.repleace_it.tmpl":  "./app/%s/internal/repo/repleace_it.go",
		"internal.docs.docs.tmpl":         "./app/%s/internal/docs/docs.go",
		"internal.docs.provider.tmpl":     "./app/%s/internal/docs/provider.go",
		"internal.entity.provider.tmpl":   "./app/%s/internal/entity/provider.go",
		"internal.entity.gen.gen.tmpl":    "./app/%s/internal/entity/gen/gen.go",
		"internal.wire.autoProvider.tmpl": "./app/%s/internal/wire/autoProvider.go",
		"internal.wire.builder.tmpl":      "./app/%s/internal/wire/builder.go",
		"internal.wire.wire.tmpl":         "./app/%s/internal/wire/wire.go",
		"internal.wire.wire.gen.tmpl":     "./app/%s/internal/wire/wire_gen.go",
		"main.tmpl":                       "./app/%s/main.go",
	}
	if projectName == "" {
		projectName = "ComeGO"
	}
	if appName == "" {
		appName = "api"
	}
	data := struct {
		AppName     string
		ProjectName string
	}{
		AppName:     appName,
		ProjectName: projectName,
	}

	// 2. 遍历映射，逐个生成文件
	for tmplPath, targetPathTmpl := range TargetMap {
		// 步骤1：处理目标路径（替换 %s 为 appName）
		targetPath := fmt.Sprintf(targetPathTmpl, appName)
		// 步骤2：获取模板文件的完整路径（假设模板文件在 ./templates/ 目录下）
		fullTmplPath := filepath.Join("./template", tmplPath)
		// 步骤3：创建目标文件的父目录（避免目录不存在导致写入失败）
		targetDir := filepath.Dir(targetPath)
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			panic(fmt.Errorf("创建目录 %s 失败：%w", targetDir, err))
		}
		// 步骤4：读取并解析模板文件
		tmpl, err := template.New(filepath.Base(fullTmplPath)).ParseFiles(fullTmplPath)
		if err != nil {
			panic(fmt.Errorf("解析模板 %s 失败：%w", fullTmplPath, err))
		}
		// 步骤5：创建目标文件（如果存在则覆盖，权限 0644）
		targetFile, err := os.Create(targetPath)
		if err != nil {
			panic(fmt.Errorf("创建目标文件 %s 失败：%w", targetPath, err))
		}
		// 延迟关闭文件，确保资源释放
		defer targetFile.Close()

		// 步骤6：渲染模板并写入目标文件
		if err := tmpl.Execute(targetFile, data); err != nil {
			panic(fmt.Errorf("渲染模板 %s 到 %s 失败：%w", fullTmplPath, targetPath, err))
		}
		fmt.Printf("✅ 成功生成文件：%s\n", targetPath)
	}
}
