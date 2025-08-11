#!/bin/bash

# 添加错误检查机制（不影响原有逻辑）
set -e

# 优化：添加日志记录（可选）
log_file="./logs/docker/build_$(date +%Y%m%d_%H%M%S).log"
exec > >(tee -a "$log_file") 2>&1

echo "=== 开始构建流程 $(date) ==="

# --- 缓存优化部分开始 ---

# 1. 推荐设置 GO111MODULE=on 以确保模块模式始终启用
#    这比 auto 更明确，能更好地配合模块缓存
export GO111MODULE=on
# 2. 设置 GOPROXY，使用 goproxy.cn 并在失败时回退到 direct
#    注意：移除了 GOPROXY 值中的多余空格
export GOPROXY="https://goproxy.cn,direct"

# 3. 在宿主机预下载 Go 模块到本地缓存 ($GOPATH/pkg/mod)
#    这是关键步骤：利用宿主机的缓存避免 Docker 构建时重复下载
echo "预下载 Go 模块到宿主机缓存..."
go mod download #下载到缓存，避免每次执行docker build都要重新下载

# --- 缓存优化部分结束 ---

echo "执行 go mod tidy..."
go mod tidy

echo "编译 Linux 二进制..."
# 确保 bin 目录存在
mkdir -p ./bin
GOOS=linux GOARCH=amd64 go build -o ./bin/go_gateway .

# 优化：添加编译缓存信息（不影响原有逻辑）
# GOCACHE 通常由 Go 自动设置，这里只是显示
if [ -n "$GOCACHE" ]; then
    echo "Go build cache location: $GOCACHE"
else
    echo "GOCACHE not explicitly set, using Go default."
fi

# 优化：并行构建镜像（不影响原有逻辑）
echo "开始并行构建 Docker 镜像..."
# 假设你的 dockerfile-dashboard 和 dockerfile-server 已经按照优化建议修改
docker build -f dockerfile-dashboard -t go-gateway-dashboard . &
pid1=$!

docker build -f dockerfile-server -t go-gateway-server . &
pid2=$!

# 等待两个构建完成
echo "等待 Docker 镜像构建完成..."
wait $pid1
wait $pid2

echo "=== 构建完成 $(date) ==="
echo "生成的镜像:"
docker images | grep "go-gateway-"

# 添加清理提示（可选）
echo "提示: 可使用 'docker system prune' 清理未使用的镜像"