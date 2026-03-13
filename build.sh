#!/bin/bash

# Lua Code Generator 构建脚本 (Unix/Linux/macOS)
set -e

# 输出颜色
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}正在构建 luagen${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""

# 检测操作系统
OS="$(uname -s)"
case "${OS}" in
    Linux*)     MACHINE=Linux;;
    Darwin*)    MACHINE=Mac;;
    MINGW*|MSYS*|CYGWIN*)    MACHINE=Windows;;
    *)          MACHINE="UNKNOWN:${OS}"
esac

echo -e "${YELLOW}检测到的操作系统: ${MACHINE}${NC}"
echo ""

# 构建
echo -e "${YELLOW}正在构建 luagen 二进制文件...${NC}"
go build -o luagen ./cmd/luagen

if [ $? -eq 0 ]; then
    echo ""
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}构建成功！${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    echo "输出: ./luagen"
    echo ""
    echo "全局安装:"
    echo "  sudo mv ./luagen /usr/local/bin/  # Linux/macOS"
    echo "  mv ./luagen ~/go/bin/            # Go bin 目录"
    echo ""
else
    echo ""
    echo -e "${RED}========================================${NC}"
    echo -e "${RED}构建失败！${NC}"
    echo -e "${RED}========================================${NC}"
    exit 1
fi
