# 代码格式化指南

## 为什么生成的代码需要格式化？

Lua Code Generator 生成的 Go 绑定代码需要经过格式化才能正常使用，这是因为：

1. **Import 语句未整理**：生成的 import 语句可能未按标准分组和排序
2. **缩进不规范**：代码缩进可能不符合 Go 官方规范
3. **格式问题**：缺少必要的空行、注释格式不标准等

## 快速开始

### 一键格式化（推荐）

使用项目提供的格式化脚本：

```bash
# Linux/macOS
./scripts/format-bindings.sh

# Windows (Git Bash)
bash scripts/format-bindings.sh

# Windows (CMD)
scripts\format-bindings.bat
```

### 手动格式化

**使用 gofmt（Go 内置）**：

```bash
gofmt -w ./lua_bindings/
```

**使用 goimports（推荐）**：

```bash
# 安装 goimports
go install golang.org/x/tools/cmd/goimports@latest

# 格式化所有绑定
goimports -w ./lua_bindings/
```

## 推荐工作流

将格式化集成到开发流程中：

```bash
# 1. 生成绑定
luagen -output ./lua_bindings ./mypkg

# 2. 格式化代码
./scripts/format-bindings.sh

# 3. 验证代码
go build ./lua_bindings/mypkg

# 4. 运行测试（如果有）
go test ./lua_bindings/mypkg
```

## 自动化集成

### Makefile

创建 `Makefile` 实现自动化：

```makefile
.PHONY: format bindings

# 格式化所有生成的绑定
format:
	./scripts/format-bindings.sh

# 生成并格式化绑定
bindings: format
	luagen -output ./lua_bindings ./mypkg
	./scripts/format-bindings.sh
```

### pre-commit hook

在 `.git/hooks/pre-commit` 中添加：

```bash
#!/bin/bash
# 自动格式化生成的代码
./scripts/format-bindings.sh
```

## 常见问题

### Q: 为什么不在生成时自动格式化？

A: 为了保持生成器的纯粹性和可移植性，格式化作为独立步骤，让用户可以选择是否格式化以及使用哪种格式化工具。

### Q: gofmt 和 goimports 有什么区别？

A:
- `gofmt`：Go 官方内置工具，只做代码格式化
- `goimports`：第三方工具，除了格式化还会自动整理和删除未使用的 import

推荐使用 `goimports`，但 `gofmt` 也完全够用。

### Q: 格式化会改变代码逻辑吗？

A: 不会。`gofmt` 和 `goimports` 只改变代码格式，不改变逻辑。

### Q: 必须格式化吗？

A: 是的，强烈建议。不格式化的代码可能无法通过 `go build` 或 `go vet` 检查。

## 更多信息

- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [gofmt documentation](https://pkg.go.dev/cmd/gofmt)
- [goimports documentation](https://pkg.go.dev/golang.org/x/tools/cmd/goimports)
