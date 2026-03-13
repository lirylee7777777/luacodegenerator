# Contributing to Lua Code Generator

感谢您对贡献的兴趣！本文档提供了为项目做贡献的指南。

## 如何贡献

### 报告 Bug

1. 先搜索现有的 issues
2. 使用 bug 报告模板
3. 包含以下信息：
   - Go 版本
   - 操作系统
   - 最小复现代码
   - 错误信息
   - 复现步骤

### 建议增强功能

1. 检查是否存在类似的请求
2. 清晰地描述增强功能
3. 解释用例
4. 如果可能，提供示例

### Pull Request

1. Fork 仓库
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 进行更改
4. 如果适用，添加测试
5. 确保所有测试通过 (`go test ./...`)
6. 提交更改 (`git commit -m 'Add amazing feature'`)
7. 推送到分支 (`git push origin feature/amazing-feature`)
8. 开启 Pull Request

## 开发环境设置

```bash
# 克隆你的 fork
git clone https://github.com/lirylee7777777/luacodegenerator.git
cd luacodegenerator

# 添加上游远程仓库
git remote add upstream https://github.com/lirylee7777777/luacodegenerator.git

# 安装依赖
go mod download

# 运行测试
go test ./...

# 构建
go build ./cmd/luagen
```

## 代码风格

- 遵循标准的 Go 约定
- 使用 `gofmt` 进行格式化
- 为导出的函数添加注释
- 为新功能编写测试

## 测试

```bash
# 运行所有测试
go test ./...

# 运行带覆盖率的测试
go test -cover ./...

# 运行特定测试
go test -v ./pkg/parser
```

## 许可证

通过贡献，您同意您的贡献将在 MIT 许可证下许可。
