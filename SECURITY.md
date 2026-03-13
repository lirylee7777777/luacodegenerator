# 安全策略

## 支持的版本
当前支持安全更新的版本：

| 版本 | 支持状态 |
| ------- | ------------------ |
| 1.0.x   | :white_check_mark: |

## 报告漏洞

请包含:
- 漏洞描述
- 复现步骤
- 潜在影响

我们将:
- 在 48 小时内确认收到
- 定期提供我们的进展更新
- 在发布修复时通知您
- 在发行说明中致谢您（如果您愿意）

## 安全最佳实践

使用 luacodegenerator 时:
- 在生产中使用前审查生成的代码
- 保持依赖项更新
- 使用 Go 的最新稳定版本
- 定期运行 `go vet` 和 `go test`

## 依赖安全

此项目依赖于:
- [gopher-lua](https://github.com/yuin/gopher-lua)
- [gluamapper](https://github.com/yuin/gluamapper)
- [gopher-luar](https://github.com/layeh/gopher-luar)

我们会监控这些依赖项的安全更新。
