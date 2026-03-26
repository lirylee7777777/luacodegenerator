package generator

import (
	"bytes"
	"fmt"
	"go/types"
	"luacodegenerator/pkg/parser"
	"luacodegenerator/pkg/templates"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
	"unicode"
)

type Config struct {
	OutputDir    string
	PackageName  string
	TemplateDir  string
	ExcludeTypes []string
	ExcludeFuncs []string
	IncludeTypes []string
	IncludeFuncs []string
}

// parseList 解析逗号分隔的列表
func ParseList(s string) []string {
	if s == "" {
		return nil
	}

	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return result
}

type Generator struct {
	pkg       *parser.PackageInfo
	config    *Config
	outputDir string
	templates *template.Template
	funcMap   template.FuncMap
}

type TemplateData struct {
	PackageName string
	PackageInfo *parser.PackageInfo
	Doc         string
	Types       []*parser.VarInfo
	Functions   []*parser.VarInfo
	Interfaces  []*parser.VarInfo
	Variables   []*parser.VarInfo
	Constants   []*parser.VarInfo
}

func Qualifier(p *types.Package) string {
	return p.Name()
}

func Contains[T comparable](slice []T, element T) bool {
	for _, v := range slice {
		if v == element {
			return true
		}
	}
	return false
}

func At[T any](slice []T, index int) T {
	l := len(slice)
	if index < 0 {
		return slice[(index+l)%l]
	}
	if index >= l {
		return slice[index%l]
	}
	return slice[index]
}

type TemplateFun func(v *parser.VarInfo, args ...string) any

// 判断首字母是否大写
func IsFirstLetterUpper(s string) bool {
	if len(s) == 0 {
		return false
	}
	// 将第一个字符转换为 rune
	firstRune := []rune(s)[0]
	return unicode.IsUpper(firstRune)
}

// 判断首字母是否小写
func IsFirstLetterLower(s string) bool {
	if len(s) == 0 {
		return false
	}
	firstRune := []rune(s)[0]
	return unicode.IsLower(firstRune)
}

func NewGenerator(result *parser.ParseResult, config *Config) (*Generator, error) {
	if config == nil {
		config = &Config{
			OutputDir:   "./lua_bindings/lua_" + result.Package.Name,
			PackageName: "bindings",
		}
	}

	gen := &Generator{
		pkg:       result.Package,
		config:    config,
		outputDir: config.OutputDir,
		funcMap:   template.FuncMap{},
	}

	return gen, nil
}

func (g *Generator) RegistTemplateFun(name string, templateFun TemplateFun) {
	g.funcMap[name] = templateFun
}

// loadTemplates 加载模板
func (g *Generator) LoadTemplates(customTemplateDir string) error {
	// 加载内置模板
	tmpl, err := templates.LoadTemplates(g.funcMap)
	if err != nil {
		return fmt.Errorf("failed to load builtin templates: %w", err)
	}

	g.templates = tmpl

	// 如果有自定义模板目录，覆盖内置模板
	if customTemplateDir != "" {
		_, err := g.templates.ParseGlob(filepath.Join(customTemplateDir, "*.tmpl"))
		if err != nil {
			return fmt.Errorf("failed to parse custom templates: %w", err)
		}
	}

	return nil
}

func (g *Generator) GenerateGoBindingFile(files []string) error {
	// 创建输出目录
	if err := os.MkdirAll(g.outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %v %v", g.outputDir, err)
	}

	outputName := "lua_" + g.pkg.Name + ".go"
	outputContent := ""

	for _, templateName := range files {
		content, err := g.generateFile(templateName)
		if err != nil {
			return fmt.Errorf("failed to generate %s: %w", templateName, err)
		}
		outputContent += content
	}

	outputPath := filepath.Join(g.outputDir, outputName)
	if err := os.WriteFile(outputPath, []byte(outputContent), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", outputName, err)
	}

	return nil
}

func (g *Generator) GenerateLuaBindingFile(files []string) error {
	// 创建输出目录
	if err := os.MkdirAll(g.outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	outputName := "lua_" + g.pkg.Name + ".lua"
	outputContent := ""

	for _, templateName := range files {
		content, err := g.generateFile(templateName)
		if err != nil {
			return fmt.Errorf("failed to generate %s: %w", templateName, err)
		}
		outputContent += content
	}

	outputPath := filepath.Join(g.outputDir, outputName)
	if err := os.WriteFile(outputPath, []byte(outputContent), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", outputName, err)
	}

	return nil
}

// generateFile 生成单个文件的内容
func (g *Generator) generateFile(templateName string) (string, error) {
	tmpl := g.templates.Lookup(templateName)
	if tmpl == nil {
		return "", fmt.Errorf("template not found: %s", templateName)
	}

	var buf bytes.Buffer
	data := g.buildTemplateData()

	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("template execution failed: %w", err)
	}

	return buf.String(), nil
}

// buildTemplateData 构建模板数据
func (g *Generator) buildTemplateData() *TemplateData {

	var types = g.filterTypes()
	var functions = g.filterFunctions()
	var variables = g.pkg.Variables
	var constants = g.pkg.Constants
	sort.Slice(types, func(i, j int) bool {
		return types[i].CommonInfo.Name < types[j].CommonInfo.Name
	})
	sort.Slice(functions, func(i, j int) bool {
		return functions[i].CommonInfo.Name < functions[j].CommonInfo.Name
	})
	sort.Slice(variables, func(i, j int) bool {
		return variables[i].CommonInfo.Name < variables[j].CommonInfo.Name
	})
	sort.Slice(constants, func(i, j int) bool {
		return constants[i].CommonInfo.Name < constants[j].CommonInfo.Name
	})
	for _, v := range types {
		structInfo := v.StructInfo
		if structInfo != nil {
			sort.Slice(structInfo.Fields, func(i, j int) bool {
				return structInfo.Fields[i].CommonInfo.Name < structInfo.Fields[j].CommonInfo.Name
			})
			sort.Slice(structInfo.Methods, func(i, j int) bool {
				return structInfo.Methods[i].CommonInfo.Name < structInfo.Methods[j].CommonInfo.Name
			})
		}
		interfaceInfo := v.InterfaceInfo
		if interfaceInfo != nil {
			sort.Slice(interfaceInfo.Methods, func(i, j int) bool {
				return interfaceInfo.Methods[i].CommonInfo.Name < interfaceInfo.Methods[j].CommonInfo.Name
			})
		}
	}

	return &TemplateData{
		PackageName: g.pkg.Name,
		PackageInfo: g.pkg,
		Doc:         g.pkg.Doc,
		Types:       types,
		Functions:   functions,
		Variables:   variables,
		Constants:   constants,
	}
}

// filterTypes 过滤类型
func (g *Generator) filterTypes() []*parser.VarInfo {
	types := make([]*parser.VarInfo, 0)

	for _, typ := range g.pkg.Types {
		// 检查排除列表
		if g.isExcluded(typ.CommonInfo.Name, g.config.ExcludeTypes) {
			continue
		}

		// 检查包含列表
		if len(g.config.IncludeTypes) > 0 && !g.isIncluded(typ.CommonInfo.Name, g.config.IncludeTypes) {
			continue
		}

		types = append(types, typ)
	}

	return types
}

// filterFunctions 过滤函数
func (g *Generator) filterFunctions() []*parser.VarInfo {
	funcs := make([]*parser.VarInfo, 0)

	for _, fn := range g.pkg.Functions {
		// 跳过方法（方法在类型中处理）
		// if fn.IsMethod {
		// 	continue
		// }

		// 检查排除列表
		if g.isExcluded(fn.CommonInfo.Name, g.config.ExcludeFuncs) {
			continue
		}

		// 检查包含列表
		if len(g.config.IncludeFuncs) > 0 && !g.isIncluded(fn.CommonInfo.Name, g.config.IncludeFuncs) {
			continue
		}

		funcs = append(funcs, fn)
	}

	return funcs
}

// isExcluded 检查是否被排除
func (g *Generator) isExcluded(name string, excludeList []string) bool {
	for _, excl := range excludeList {
		if name == excl {
			return true
		}
	}
	return false
}

// isIncluded 检查是否被包含
func (g *Generator) isIncluded(name string, includeList []string) bool {
	for _, incl := range includeList {
		if name == incl {
			return true
		}
	}
	return false
}
