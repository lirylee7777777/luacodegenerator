# Changelog

本文档记录项目的所有重要更改。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)，
项目遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [Unreleased]

## [1.0.2] - 2026-03-26

### 重大变更
- 🎯 **完全自举**：项目的解析器和生成器核心逻辑已使用 Lua 重新实现，不再依赖 Go 版本的解析和生成代码
- 🔧 **工具链可切换**：main.lua 支持在 Go 版本和 Lua 版本工具之间切换

### 新增
- 📦 **Go 官方库绑定扩展**：新增 35+ 个生产就绪的 Go 标准库绑定包
- 🗂️ **分类目录结构**：lua_bindings 目录按 Go 官方库结构重新组织，分为以下类别：
  - `crypto/` - 加密相关库（md5 等）
  - `encoding/` - 编码相关库（json 等）
  - `go/` - Go 语言核心库（ast, parser, types, token, importer）
  - `io/` - I/O 相关库（fs 等）
  - `net/` - 网络库（http, url, net, netip）
  - `os/` - 操作系统接口（os, exec）
  - `path/` - 路径处理（filepath）
  - `text/` - 文本处理（template）
- 🌐 **新增绑定包**：
  - `lua_ast` - Go AST 解析
  - `lua_parser` - Go 源码解析
  - `lua_types` - Go 类型系统
  - `lua_token` - Go 词法分析
  - `lua_importer` - Go 导入管理
  - `lua_template` - Go 模板引擎
  - `lua_embed` - 嵌入文件系统
  - `lua_bytes` - 字节操作
  - `lua_context` - 上下文管理
  - `lua_errors` - 错误处理
  - `lua_fs` - 文件系统操作
  - `lua_md5` - MD5 哈希
  - 以及更多...

### 更改
- 🏗️ **架构重构**：将 Go 实现的解析器和生成器逻辑迁移至 Lua 实现
- 📁 **目录重组**：lua_bindings 下所有绑定包按功能分类，目录结构更清晰
- 🔄 **示例更新**：example 中的项目已更新，使用新的分类绑定结构
- ⚡ **性能优化**：通过 Lua 虚拟机池机制更好地兼容 Go 多线程环境

### 优化
- 📝 **代码生成改进**：优化了生成代码的类型转换和错误处理
- 🔍 **解析能力增强**：Lua 版本解析器支持更复杂的 Go 语法特性

## [1.0.1] - 2026-03-17

### 更改
- 调整了构造函数的生成方式

### 新增
- lua_bindings 目录下生成了更多开箱即用的绑定包

## [1.0.0] - 2026-03-13

### 新增
- 初始发布
- 带有完整类型支持的 Go AST 解析器
- 带有模板自定义的代码生成器
- 支持结构体、接口、泛型
- 双向 Go ↔ Lua 类型转换
- 命令行接口
- 16 个生成的绑定示例
