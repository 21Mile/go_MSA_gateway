#!/usr/bin/env bash
set -Eeuo pipefail

# 日志
log_file="./logs/docker/build_$(date +%Y%m%d_%H%M%S).log"
mkdir -p "$(dirname "$log_file")"
exec > >(tee -a "$log_file") 2>&1
echo "=== 开始构建流程 $(date) ==="

# Go 模块设置（国内代理 + 固定模块模式）
export GO111MODULE=on
export GOPROXY="https://goproxy.cn,direct"

echo "执行 go mod tidy..."
go mod tidy

echo "预下载 Go 模块（加速本地编译）..."
go mod download

echo "编译 Linux/amd64 静态二进制..."
mkdir -p ./bin
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o ./bin/go_gateway .

echo "Go build cache:"
echo "GOMODCACHE=${GOMODCACHE:-$GOPATH/pkg/mod}"
echo "GOCACHE=${GOCACHE:-默认（由 Go 自动管理）}"

# 并行构建两个镜像（仅拷贝二进制与配置）
echo "开始并行构建 Docker 镜像..."
docker build -f dockerfile-server -t go-gateway-server . &
pid1=$!
docker build -f dockerfile-dashboard -t go-gateway-dashboard . &
pid2=$!

echo "等待 Docker 镜像构建完成..."
wait $pid1
wait $pid2

echo "=== 构建完成 $(date) ==="
echo "生成的镜像:"
docker images | grep "go-gateway-"

echo "提示: 可使用 'docker system prune' 清理未使用的镜像、构建缓存"
