package provider

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// ScanResult 存储扫描结果（优化：仅保留相关包）
type ScanResult struct {
	Components map[string][]string // 包路径 -> 构造函数名列表
	Endpoints  map[string][]string // 包路径 -> 端点类型名列表
	// 移除AllImports，改为动态计算相关包
}
type Config struct {
	Annotations     string
	AppRoot         string
	AppName         string
	ExcludeDirs     []string
	AnnoFullPackage string
	WirePackage     string
}

var config Config

// Generate 生成入口
func Generate(c Config) {
	config = c
	if err := generateProvider(config.Annotations, config.AppName); err != nil {
		fmt.Fprintf(os.Stderr, "生成provider失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("autoProvider.go 生成成功")
}

func generateProvider(annoPath string, appName string) error {
	// 1. 扫描文件
	files, err := scanInternalFiles(fmt.Sprintf(config.AppRoot))
	if err != nil {
		return fmt.Errorf("扫描文件失败: %w", err)
	}
	if len(files) == 0 {
		fmt.Println("未找到符合条件的internal文件")
		return nil
	}

	// 2. 解析Component实现和Provider方法
	scanResult, err := parseComponentAndProvider(files)
	if err != nil {
		return fmt.Errorf("解析Component失败: %w", err)
	}

	// 3. 渲染模板（仅导入相关包）
	if err := renderAndWriteTemplate(scanResult, appName); err != nil {
		return fmt.Errorf("渲染模板失败: %w", err)
	}

	return nil
}

// scanInternalFiles 扫描目标文件（排除无关目录）
func scanInternalFiles(root string) ([]string, error) {
	var goFiles []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		normalizedPath := strings.ReplaceAll(path, "\\", "/")

		// 排除指定目录
		for _, exclude := range config.ExcludeDirs {
			excludePath := strings.ReplaceAll(exclude, "\\", "/")
			if info.IsDir() && strings.Contains(normalizedPath, excludePath) {
				return filepath.SkipDir
			}
		}

		// 只处理业务代码 go 文件
		if !info.IsDir() && filepath.Ext(path) == ".go" &&
			strings.Contains(normalizedPath, "internal") &&
			!strings.Contains(normalizedPath, "/gen/") {

			absPath, err := filepath.Abs(path)
			if err != nil {
				return err
			}
			goFiles = append(goFiles, absPath)
		}
		return nil
	})
	return goFiles, err
}

// parseComponentAndProvider 核心：识别Component实现者 + 解析Provider方法提取New构造函数
func parseComponentAndProvider(files []string) (*ScanResult, error) {
	result := &ScanResult{
		Components: make(map[string][]string),
		Endpoints:  make(map[string][]string),
	}

	// Component接口的方法签名：Provider() wire.ProviderSet
	componentMethodName := "Provider"
	providerSetType := "wire.ProviderSet"

	for _, file := range files {
		fset := token.NewFileSet()
		node, err := parser.ParseFile(fset, file, nil, parser.AllErrors|parser.ParseComments)
		if err != nil {
			fmt.Printf("警告：解析文件%s失败: %v，跳过\n", file, err)
			continue
		}

		// 获取文件所在包路径（仅目录，无文件）
		pkgDir := filepath.Dir(file)
		log.Println(pkgDir)
		filePkgPath, err := getPackagePath(pkgDir)
		if err != nil {
			fmt.Printf("警告：获取包路径失败(%s): %v，跳过\n", file, err)
			continue
		}

		// 第一步：找到所有实现Component接口的类型
		componentTypes := findComponentImplementations(node, componentMethodName, providerSetType)

		// 第二步：获取当前文件中anno包的实际别名
		annoAlias := getAnnoPackageAlias(node)

		// 第三步：处理每个Component类型（仅当有构造函数/Endpoint时记录包）
		hasRelevantContent := false
		for _, typName := range componentTypes {
			// 提取New构造函数
			newFuncs := extractNewFuncsFromProvider(node, typName)
			if len(newFuncs) > 0 {
				result.Components[filePkgPath] = append(result.Components[filePkgPath], newFuncs...)
				hasRelevantContent = true
			}

			// 识别Endpoint
			if isEndpointImplementation(node, typName, annoAlias) {
				result.Endpoints[filePkgPath] = append(result.Endpoints[filePkgPath], typName)
				hasRelevantContent = true
			}
		}

		// 调试：打印有相关内容的包
		if hasRelevantContent {
			fmt.Printf("识别到相关包：%s\n", filePkgPath)
		}
	}

	return result, nil
}

// getAnnoPackageAlias 获取当前文件中anno包的导入别名
func getAnnoPackageAlias(node *ast.File) string {
	defaultAlias := "anno"
	for _, imp := range node.Imports {
		impPath := strings.Trim(imp.Path.Value, "\"")
		if impPath == config.AnnoFullPackage {
			if imp.Name != nil {
				return imp.Name.Name
			}
			return defaultAlias
		}
	}
	return defaultAlias
}

// findComponentImplementations 找到所有实现Component接口的类型
func findComponentImplementations(node *ast.File, methodName, returnType string) []string {
	var componentTypes []string

	for _, decl := range node.Decls {
		funcDecl, ok := decl.(*ast.FuncDecl)
		if !ok || funcDecl.Name == nil || funcDecl.Name.Name != methodName {
			continue
		}

		if funcDecl.Recv == nil || len(funcDecl.Recv.List) == 0 {
			continue
		}

		if !isReturnTypeMatch(funcDecl, returnType) {
			continue
		}

		recvType := funcDecl.Recv.List[0].Type
		typName := getReceiverTypeName(recvType)
		if typName == "" || contains(componentTypes, typName) {
			continue
		}

		componentTypes = append(componentTypes, typName)
	}

	return componentTypes
}

// isReturnTypeMatch 检查函数返回值是否匹配wire.ProviderSet
func isReturnTypeMatch(funcDecl *ast.FuncDecl, targetType string) bool {
	parts := strings.Split(targetType, ".")
	if len(parts) != 2 {
		return false
	}
	targetPkg, targetTypeName := parts[0], parts[1]

	if len(funcDecl.Type.Results.List) != 1 {
		return false
	}

	resultType := funcDecl.Type.Results.List[0].Type
	selExpr, ok := resultType.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	pkgIdent, ok := selExpr.X.(*ast.Ident)
	if !ok || pkgIdent.Name != targetPkg {
		return false
	}
	if selExpr.Sel.Name != targetTypeName {
		return false
	}

	return true
}

// getReceiverTypeName 提取方法接收者的类型名
func getReceiverTypeName(recvType ast.Expr) string {
	switch t := recvType.(type) {
	case *ast.StarExpr:
		if ident, ok := t.X.(*ast.Ident); ok {
			return ident.Name
		}
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return t.Sel.Name
	}
	return ""
}

// extractNewFuncsFromProvider 解析Provider()方法体，提取New构造函数
func extractNewFuncsFromProvider(node *ast.File, typName string) []string {
	var newFuncs []string

	providerFunc := findProviderMethod(node, typName)
	if providerFunc == nil {
		return newFuncs
	}

	for _, stmt := range providerFunc.Body.List {
		returnStmt, ok := stmt.(*ast.ReturnStmt)
		if !ok || len(returnStmt.Results) == 0 {
			continue
		}

		returnExpr := returnStmt.Results[0]
		funcs := resolveNewSetExpressions(returnExpr, node)
		newFuncs = append(newFuncs, funcs...)
	}

	return newFuncs
}

// resolveNewSetExpressions 递归解析表达式，提取wire.NewSet中的构造函数名
func resolveNewSetExpressions(expr ast.Expr, node *ast.File) []string {
	var funcs []string

	callExpr, ok := expr.(*ast.CallExpr)
	if ok {
		selExpr, ok := callExpr.Fun.(*ast.SelectorExpr)
		if ok && selExpr.Sel.Name == "NewSet" {
			pkgIdent, ok := selExpr.X.(*ast.Ident)
			if ok && pkgIdent.Name == "wire" {
				for _, arg := range callExpr.Args {
					subFuncs := resolveNewSetArg(arg)
					funcs = append(funcs, subFuncs...)
				}
				return funcs
			}
		}

		for _, arg := range callExpr.Args {
			subFuncs := resolveNewSetExpressions(arg, node)
			funcs = append(funcs, subFuncs...)
		}
	}

	if _, ok := expr.(*ast.Ident); ok {
		varDef := findVariableDefinition(expr.(*ast.Ident).Name, node)
		if varDef != nil {
			subFuncs := resolveNewSetExpressions(varDef, node)
			funcs = append(funcs, subFuncs...)
		}
	}

	return funcs
}

// resolveNewSetArg 解析wire.NewSet的单个参数
func resolveNewSetArg(arg ast.Expr) []string {
	var funcs []string

	ident, ok := arg.(*ast.Ident)
	if ok && ident.Name != "" {
		funcs = append(funcs, ident.Name)
		return funcs
	}

	callExpr, ok := arg.(*ast.CallExpr)
	if ok {
		ident, ok := callExpr.Fun.(*ast.Ident)
		if ok && ident.Name != "" {
			funcs = append(funcs, ident.Name)
			return funcs
		}
	}

	selExpr, ok := arg.(*ast.SelectorExpr)
	if ok {
		funcs = append(funcs, selExpr.Sel.Name)
		return funcs
	}

	return funcs
}

// findProviderMethod 找到指定类型的Provider()方法
func findProviderMethod(node *ast.File, typName string) *ast.FuncDecl {
	for _, decl := range node.Decls {
		funcDecl, ok := decl.(*ast.FuncDecl)
		if !ok || funcDecl.Name == nil || funcDecl.Name.Name != "Provider" {
			continue
		}

		if funcDecl.Recv == nil || len(funcDecl.Recv.List) == 0 {
			continue
		}

		recvTypeName := getReceiverTypeName(funcDecl.Recv.List[0].Type)
		if recvTypeName == typName {
			return funcDecl
		}
	}
	return nil
}

// findVariableDefinition 查找变量定义
func findVariableDefinition(varName string, node *ast.File) ast.Expr {
	for _, decl := range node.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.VAR {
			continue
		}

		for _, spec := range genDecl.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)
			if !ok || len(valueSpec.Names) == 0 {
				continue
			}

			if valueSpec.Names[0].Name == varName && len(valueSpec.Values) > 0 {
				return valueSpec.Values[0]
			}
		}
	}
	return nil
}

// isEndpointImplementation 识别嵌入Handler/EndPoint的类型
func isEndpointImplementation(node *ast.File, typName, annoAlias string) bool {
	for _, decl := range node.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.TYPE {
			continue
		}

		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok || typeSpec.Name.Name != typName {
				continue
			}

			// 检查结构体：嵌入EndPoint 或 嵌入Handler
			structType, ok := typeSpec.Type.(*ast.StructType)
			if ok {
				for _, field := range structType.Fields.List {
					if len(field.Names) == 0 { // 嵌入字段
						selExpr, ok := field.Type.(*ast.SelectorExpr)
						if ok && selExpr.X.(*ast.Ident).Name == annoAlias {
							if selExpr.Sel.Name == "EndPoint" || selExpr.Sel.Name == "Handler" {
								return true
							}
						}
					}
				}
			}

			// 检查接口：嵌入EndPoint
			interfaceType, ok := typeSpec.Type.(*ast.InterfaceType)
			if ok {
				for _, method := range interfaceType.Methods.List {
					if len(method.Names) == 0 {
						selExpr, ok := method.Type.(*ast.SelectorExpr)
						if ok && selExpr.X.(*ast.Ident).Name == annoAlias && selExpr.Sel.Name == "EndPoint" {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

// getPackagePath 转换为正确的模块包路径
func getPackagePath(dir string) (string, error) {
	moduleRoot := "ComeGO"
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}

	normalizedDir := strings.ReplaceAll(absDir, "\\", "/")
	appIndex := strings.Index(normalizedDir, "/app/")
	if appIndex == -1 {
		appIndex = strings.Index(normalizedDir, "\\app\\")
		if appIndex == -1 {
			return "", fmt.Errorf("目录不在app下: %s", dir)
		}
		appIndex += len("\\app\\")
	} else {
		appIndex += len("/app/")
	}

	pkgPath := fmt.Sprintf("%s/app/%s", moduleRoot, normalizedDir[appIndex:])
	return pkgPath, nil
}

// convertToLongPath 生成包别名
func convertToLongPath(pkgPath string) string {
	modulePrefix := "ComeGO/"
	pkgPath = strings.TrimPrefix(pkgPath, modulePrefix)

	parts := strings.Split(pkgPath, "/")
	var camelParts []string
	for _, part := range parts {
		if part != "" && part != "." && part != ".." {
			camelParts = append(camelParts, strings.Title(part))
		}
	}

	return strings.Join(camelParts, "")
}

// renderAndWriteTemplate 核心优化：仅导入相关包
func renderAndWriteTemplate(result *ScanResult, appName string) error {
	// 模板内容
	const templateContent = `// Code generated by scan_annotations. DO NOT EDIT.
package wire

import (
{{.Imports}}
)

// InjectEnd 自动聚合所有Endpoint类型
func InjectEnd(
{{.Endpoints}}
) (OK bool) {
	return true
}

// AutoProvider 自动聚合所有Component构造函数
var AutoProvider = wire.NewSet(
InjectEnd,
{{.Components}}
)

// 全局 Provider，供 Wire 组装使用（可直接引用 AutoProvider）
var Provider = wire.NewSet(AutoProvider)
`

	// ========== 关键：筛选仅相关的包 ==========
	// 1. 收集所有有Component/Endpoint的包
	relevantPkgs := make(map[string]bool)
	for pkg := range result.Components {
		relevantPkgs[pkg] = true
	}
	for pkg := range result.Endpoints {
		relevantPkgs[pkg] = true
	}

	// 2. 必加wire包
	relevantPkgs[config.WirePackage] = true

	// 3. 生成导入语句（仅相关包）
	importMap := make(map[string]string) // 包路径→别名，防重
	// 先处理wire包
	importMap["wire"] = config.WirePackage
	// 处理业务相关包
	for pkg := range relevantPkgs {
		if pkg == config.WirePackage {
			continue // 已处理
		}
		alias := convertToLongPath(pkg)
		// 别名去重
		baseAlias := alias
		suffix := 1
		for importMap[alias] != "" {
			alias = fmt.Sprintf("%s%d", baseAlias, suffix)
			suffix++
		}
		importMap[alias] = pkg
	}

	// 生成import行
	var importLines []string
	for alias, pkg := range importMap {
		importLines = append(importLines, fmt.Sprintf("\t%s \"%s\"", alias, pkg))
	}
	importStr := strings.Join(importLines, "\n")

	// ========== 处理Endpoint参数 ==========
	var endpointParams []string
	for pkg, types := range result.Endpoints {
		// 找到包对应的别名
		alias := ""
		for k, v := range importMap {
			if v == pkg {
				alias = k
				break
			}
		}
		if alias == "" {
			alias = convertToLongPath(pkg)
		}
		// 生成参数
		for _, typ := range types {
			paramName := strings.ToLower(typ[:1]) + typ[1:]
			endpointParams = append(endpointParams, fmt.Sprintf("\t%s %s.%s", paramName, alias, typ))
		}
	}
	endpointStr := strings.Join(endpointParams, ",\n")
	if endpointStr == "" {
		endpointStr = "\t// 暂无Endpoint类型"
	} else {
		endpointStr += ",\n"
	}
	// ========== 处理Component构造函数 ==========
	var componentProviders []string
	for pkg, ctors := range result.Components {
		// 找到包对应的别名
		alias := ""
		for k, v := range importMap {
			if v == pkg {
				alias = k
				break
			}
		}
		if alias == "" {
			alias = convertToLongPath(pkg)
		}
		// 生成构造函数引用
		for _, ctor := range ctors {
			componentProviders = append(componentProviders, fmt.Sprintf("\t%s.%s,", alias, ctor))
		}
	}
	componentStr := strings.Join(componentProviders, "\n")
	if componentStr == "" {
		componentStr = "\t// 暂无Component构造函数"
	}
	// ========== 渲染模板 ==========
	tpl, err := template.New("autoProvider").Parse(templateContent)
	if err != nil {
		return fmt.Errorf("解析模板失败: %w", err)
	}

	// 定义模板数据
	templateData := struct {
		Imports    string
		Endpoints  string
		Components string
	}{
		Imports:    importStr,
		Endpoints:  endpointStr,
		Components: componentStr,
	}

	var buf bytes.Buffer
	if err := tpl.Execute(&buf, templateData); err != nil {
		return fmt.Errorf("执行模板失败: %w", err)
	}

	// ========== 写入文件 ==========
	outputDir := filepath.Join(config.AppRoot, "internal", "wire")
	abs, err := filepath.Abs(outputDir)
	fmt.Println("输出目录", abs)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	outputFile := filepath.Join(outputDir, "autoProvider.go")
	if err := os.WriteFile(outputFile, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}

// contains 检查切片是否包含元素
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
