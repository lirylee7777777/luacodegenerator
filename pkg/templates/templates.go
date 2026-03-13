package templates

import (
	"embed"
	"io/fs"
	"text/template"
)

//go:embed *.tmpl
var TemplateFS embed.FS

// LoadTemplates 加载所有模板
func LoadTemplates(funcMap template.FuncMap) (*template.Template, error) {
	tmpl := template.New("lua").Funcs(funcMap)

	// 遍历嵌入的文件系统
	err := fs.WalkDir(TemplateFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录
		if d.IsDir() {
			return nil
		}

		// 只处理 .tmpl 文件
		if len(path) > 5 && path[len(path)-5:] == ".tmpl" {
			// 读取文件内容
			content, err := TemplateFS.ReadFile(path)
			if err != nil {
				return err
			}

			// 解析模板
			_, err = tmpl.New(path).Parse(string(content))
			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return tmpl, nil
}

// GetTemplate 获取特定模板
func GetTemplate(name string, funcMap template.FuncMap) (*template.Template, error) {
	tmpl, err := LoadTemplates(funcMap)
	if err != nil {
		return nil, err
	}

	return tmpl.Lookup(name), nil
}
