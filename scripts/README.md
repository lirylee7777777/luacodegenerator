# Scripts

此目录包含用于辅助开发的脚本。

## format-bindings.sh

格式化 `lua_bindings/` 目录下所有生成的 Go 代码。

### 用法

```bash
# Linux/macOS
./scripts/format-bindings.sh

# Windows (Git Bash)
bash scripts/format-bindings.sh

# Windows (CMD)
scripts\format-bindings.bat
```

### 功能

- 自动检测并使用 `goimports`（如果可用）或 `gofmt`
- 递归格式化 `lua_bindings/` 目录下的所有 `.go` 文件
- 显示格式化进度和统计信息
- 彩色输出提升用户体验

### 依赖

**必需**：
- Go 工具链（提供 `gofmt`）

**可选**：
- `goimports` - 提供更好的 import 整理功能

安装 goimports：
```bash
go install golang.org/x/tools/cmd/goimports@latest
```

### 为什么需要格式化？

luagen 生成的 Go 代码可能存在：
- import 语句未分组或排序
- 代码缩进不符合 Go 规范
- 缺少必要的空行
- 注释格式不规范

格式化后代码将符合 Go 官方规范，可以直接使用。
