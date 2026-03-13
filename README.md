# Lua Code Generator

![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)
![Lua](https://img.shields.io/badge/Lua-5.1-000080?style=flat&logo=lua)
![License](https://img.shields.io/badge/License-MIT-yellow.svg)
![GitHub stars](https://img.shields.io/github/stars/lirylee7777777/luacodegenerator?style=social)

## 🌟 亮点

**自举代码生成器** - 该工具使用自己生成的 Lua 绑定！

一个基于 [gopher-lua](https://github.com/yuin/gopher-lua) 的强大 Go 到 Lua 绑定生成器，能够自动为 Go 包创建 Lua 绑定，具有完整的类型安全和无缝的互操作性。

## ✨ 核心特性

- 🔄 **自举特性**：使用自身生成自己的 Lua 绑定（pkg/lua_parser 和 pkg/lua_generator）
- 🔍 **完整的 Go AST 解析**：全面支持类型、函数、变量、常量
- 🏗️ **复杂类型支持**：结构体、接口、泛型、数组、映射、通道
- 🔄 **自动类型转换**：Go ↔ Lua 双向类型转换
- 🎯 **灵活过滤**：包含/排除特定类型和函数
- 📝 **模板自定义**：可定制的代码生成模板
- 🌐 **丰富的示例**：16+ 生产就绪的绑定（http, json, os, strings 等）

## 🚀 快速开始

### 安装

```bash
go install luacodegenerator/cmd/luagen@latest
```

### 基本用法

```bash
# 为 Go 包生成绑定
luagen ./path/to/package

# 指定输出目录
luagen -output ./lua_bindings ./path/to/package

# 仅绑定特定类型
luagen -include-types MyType,AnotherType ./path/to/package

# 排除特定函数
luagen -exclude-funcs InternalFunc ./path/to/package
```

### 示例

**Go 代码** (`mypkg/person.go`):

```go
package mypkg

type Person struct {
    Name string
    Age  int
}

func (p *Person) SayHello() string {
    return "Hello, " + p.Name
}

func NewPerson(name string, age int) *Person {
    return &Person{Name: name, Age: age}
}
```

**生成绑定**:

```bash
luagen ./mypkg
```

**格式化生成的代码**:

```bash
# 使用 goimports 格式化（推荐）
goimports -w ./lua_bindings/mypkg/
```

**在 Lua 中使用**:

```lua
local mypkg = require("mypkg")

local person = mypkg.NewPerson("Alice", 30)
print(person.Name)        -- Alice
print(person:SayHello())  -- Hello, Alice
```

## 📋 命令行选项

```
Usage: luagen [options] <package-path>

Options:
  -output string
        输出目录（默认：./lua_bindings/lua_<packagename>）
  -include-types string
        仅包含的类型列表，逗号分隔（空 = 全部）
  -include-funcs string
        仅包含的函数列表，逗号分隔（空 = 全部）
  -exclude-types string
        排除的类型列表，逗号分隔
  -exclude-funcs string
        排除的函数列表，逗号分隔
  -template string
        自定义模板目录
  -verbose
        启用详细输出
  -version
        显示版本信息
  -json
        创建 JSON 文件保存解析结果
```

## 📚 详细文档

- 📖 [完整文档](docs/README.md) - 架构设计、类型支持、代码格式化指南
- 🤝 [贡献指南](docs/CONTRIBUTING.md) - 如何参与项目贡献
- 📝 [更新日志](docs/CHANGELOG.md) - 版本历史和变更记录
- 🎨 [代码格式指南](docs/FORMAT_CODE_GUIDE.md) - 生成代码的格式化方法

## 🔧 从源码构建

### Linux / macOS

```bash
# 克隆仓库
git clone https://github.com/lirylee7777777/luacodegenerator.git
cd luacodegenerator

# 使用构建脚本（推荐）
./build.sh

# 或直接使用 go build
go build ./cmd/luagen
```

### Windows

```cmd
# 克隆仓库
git clone https://github.com/lirylee7777777/luacodegenerator.git
cd luacodegenerator

# 使用构建脚本（推荐）
build.bat

# 或直接使用 go build
go build ./cmd/luagen
```

## 📊 支持的类型

| Go 类型 | Lua 类型 | 说明 |
|---------|----------|------|
| int, int8-64, uint, uint8-64 | number | 自动转换 |
| float32, float64 | number | 自动转换 |
| string | string | 直接映射 |
| bool | boolean | 直接映射 |
| struct | userdata | 带方法绑定 |
| interface | userdata | 动态分发 |
| slice, array | table | 从 1 开始索引 |
| map | table | 键值对 |
| chan | userdata | 通道操作 |
| func | userdata | 可调用的 userdata |

## 🧪 测试

```bash
# 运行所有测试
go test ./...

# 测试特定包
go test ./pkg/parser
go test ./pkg/generator
```

## 📚 生成的绑定示例

项目包含 16+ 个生产就绪的绑定，展示实际使用场景：

- **lua_http**：完整的 HTTP 客户端/服务器支持
- **lua_json**：JSON 编码/解码
- **lua_os**：操作系统接口
- **lua_strings**：字符串操作
- **lua_regexp**：正则表达式
- **lua_io**：I/O 操作
- **lua_time**：时间和日期函数
- **lua_flag**：命令行标志解析
- **lua_fmt**：格式化 I/O
- **lua_lua**：Lua 运行时集成
- **lua_gin**：Gin Web 框架
- **lua_url**：URL 解析
- 以及更多...

每个绑定都是如何使用 luagen 的完整示例。详见 [完整文档](docs/README.md#生成的绑定示例)。

## 🤝 贡献

欢迎贡献！请参阅 [贡献指南](docs/CONTRIBUTING.md) 了解详情。

## 📄 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件。

## 🙏 致谢

基于 [gopher-lua](https://github.com/yuin/gopher-lua) 构建，这是一个用纯 Go 实现的 Lua 5.1 虚拟机。

## 📞 支持

- 🐛 [报告问题](https://github.com/lirylee7777777/luacodegenerator/issues)
- 💬 [讨论区](https://github.com/lirylee7777777/luacodegenerator/discussions)
- 📧 [安全漏洞报告](SECURITY.md)

## 🔗 相关项目

- [gopher-lua](https://github.com/yuin/gopher-lua) - Go 中的 Lua 5.1 VM
- [gluamapper](https://github.com/yuin/gluamapper) - Go 结构体到 Lua 表的映射
- [gopher-luar](https://github.com/layeh/gopher-luar) - Go 到 Lua 的绑定
