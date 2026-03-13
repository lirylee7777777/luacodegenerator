#!/bin/bash

# Lua Code Generator - 格式化生成的绑定代码
# 此脚本会格式化 lua_bindings 目录下的所有 Go 代码

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 配置
BINDINGS_DIR="./lua_bindings"

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}格式化生成的绑定代码${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""

# 检查目录是否存在
if [ ! -d "$BINDINGS_DIR" ]; then
    echo -e "${RED}错误: 绑定目录不存在: $BINDINGS_DIR${NC}"
    echo "请先运行 luagen 生成绑定代码"
    exit 1
fi

# 检查是否安装了 goimports
if command -v goimports &> /dev/null; then
    FORMAT_TOOL="goimports"
    echo -e "${YELLOW}使用 goimports 格式化工具...${NC}"
elif command -v gofmt &> /dev/null; then
    FORMAT_TOOL="gofmt"
    echo -e "${YELLOW}使用 gofmt 格式化工具...${NC}"
    echo -e "${YELLOW}提示: 安装 goimports 可以获得更好的格式化效果${NC}"
    echo -e "${YELLOW}  安装命令: go install golang.org/x/tools/cmd/goimports@latest${NC}"
else
    echo -e "${RED}错误: 未找到格式化工具${NC}"
    echo "请安装 gofmt (Go 自带) 或 goimports"
    exit 1
fi

echo ""

# 计数器
TOTAL_FILES=0
FORMATTED_FILES=0

# 查找所有 .go 文件并格式化
echo -e "${YELLOW}正在格式化 Go 文件...${NC}"
echo ""

while IFS= read -r -d '' file; do
    TOTAL_FILES=$((TOTAL_FILES + 1))

    # 获取相对路径
    rel_path="${file#$BINDINGS_DIR/}"

    echo -n "  格式化: $rel_path ... "

    if [ "$FORMAT_TOOL" = "goimports" ]; then
        goimports -w "$file" 2>/dev/null && {
            echo -e "${GREEN}✓${NC}"
            FORMATTED_FILES=$((FORMATTED_FILES + 1))
        } || echo -e "${RED}✗${NC}"
    else
        gofmt -w "$file" 2>/dev/null && {
            echo -e "${GREEN}✓${NC}"
            FORMATTED_FILES=$((FORMATTED_FILES + 1))
        } || echo -e "${RED}✗${NC}"
    fi
done < <(find "$BINDINGS_DIR" -name "*.go" -type f -print0)

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}格式化完成！${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo "总计文件: $TOTAL_FILES"
echo "成功格式化: $FORMATTED_FILES"
echo ""

if [ $FORMATTED_FILES -eq $TOTAL_FILES ]; then
    echo -e "${GREEN}✓ 所有文件格式化成功！${NC}"
    echo ""
    echo "下一步:"
    echo "  1. 验证代码: go build ./lua_bindings/..."
    echo "  2. 运行测试: go test ./lua_bindings/..."
else
    echo -e "${YELLOW}⚠ 部分文件格式化失败${NC}"
    echo "请检查上述错误信息"
fi
echo ""
