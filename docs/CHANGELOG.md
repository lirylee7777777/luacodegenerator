# Changelog

本文档记录项目的所有重要更改。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)，
项目遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [Unreleased]

### 新增
- 自举能力（工具生成自己的绑定）
- 基于 Lua 的解析器和生成器实现
- 16+ 个生产就绪的绑定示例
- 跨平台构建脚本
- 包含架构文档的全面 README
- CONTRIBUTING.md 和 CHANGELOG.md 文档

### 更改
- 改进解析器中的错误处理
- 增强了带有自定义函数的模板系统
- 改进了复杂类型的类型转换

## [1.0.0] - 2026-03-13

### 新增
- 初始发布
- 带有完整类型支持的 Go AST 解析器
- 带有模板自定义的代码生成器
- 支持结构体、接口、泛型
- 双向 Go ↔ Lua 类型转换
- 命令行接口
- 16 个生成的绑定示例
