#!/bin/bash

# MemSelf 构建脚本

set -e  # 遇到错误时退出

echo "Building MemSelf..."

# 创建 bin 目录
mkdir -p bin

# 构建主程序
echo "Building memself..."
go build -o bin/memself ./cmd/memself/main.go

echo "Build completed. Binary is located at bin/memself"

# 显示二进制文件信息
echo "Binary info:"
ls -la bin/memself